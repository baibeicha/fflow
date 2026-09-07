package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/baibeicha/fflow/internal/fflow/locale"
	"github.com/baibeicha/fflow/internal/fflow/ui"
	"github.com/baibeicha/fflow/pkg/files"
	pool2 "github.com/baibeicha/fflow/pkg/pool"
	"github.com/baibeicha/fflow/pkg/telemetry"
	"github.com/panjf2000/ants/v2"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var (
	flowPaths      []string
	flowRecursive  bool
	flowExtensions []string
	flowBlacklist  []string
	flowMinSize    string
	flowMaxSize    string
	flowYamlFile   string
	flowInlineCmd  string
	flowLoadEnv    bool
	flowLimit      string
	flowOffset     string
	flowHeaders    []string
)

var flowCmd = &cobra.Command{
	Use:     "flow",
	Short:   locale.T("commands.flow.short"),
	Long:    locale.T("commands.flow.long"),
	Example: `fflow flow -re .go -c "var OUT=./bkp ; copy -d ${OUT} ; filter --ext .txt ; cmd --exec 'echo {}'"`,
	RunE:    runFlow,
}

func init() {
	flowCmd.Flags().StringSliceVarP(&flowPaths, "path", "p", []string{"."}, locale.T("flags.path"))
	flowCmd.Flags().BoolVarP(&flowRecursive, "recursive", "r", false, locale.T("flags.recursive"))
	flowCmd.Flags().StringSliceVarP(&flowExtensions, "extensions", "e", nil, locale.T("flags.extensions"))
	flowCmd.Flags().StringSliceVar(&flowBlacklist, "blacklist", nil, locale.T("flags.blacklist"))
	flowCmd.Flags().StringVar(&flowMinSize, "min-size", "", locale.T("flags.min_size"))
	flowCmd.Flags().StringVar(&flowMaxSize, "max-size", "", locale.T("flags.max_size"))
	flowCmd.Flags().StringVarP(&flowYamlFile, "file", "f", "", locale.T("flags.flow_file"))
	flowCmd.Flags().StringVarP(&flowInlineCmd, "cmd", "c", "", locale.T("flags.flow_cmd"))
	flowCmd.Flags().BoolVar(&flowLoadEnv, "env", false, locale.T("flags.flow_env"))
	flowCmd.Flags().StringVarP(&flowLimit, "limit", "l", "", locale.T("flags.flow_limit"))
	flowCmd.Flags().StringVarP(&flowOffset, "offset", "o", "", locale.T("flags.flow_offset"))
	flowCmd.Flags().StringSliceVarP(&flowHeaders, "header", "H", nil, locale.T("flags.header"))
}

// runFlow executes the flow command logic, routing to either DAG or Linear pipeline execution.
func runFlow(cmd *cobra.Command, args []string) (err error) {
	start := time.Now()

	var recordedFiles, recordedBytes int64

	defer func() {
		telemetry.Record("flow", recordedFiles, recordedBytes, start, err)
	}()

	if flowYamlFile == "" && flowInlineCmd == "" {
		return errors.New(locale.T("messages.errors.flow_no_pipeline"))
	}

	ui.Title(locale.T("commands.flow.short"))

	paths := flowPaths
	if len(args) > 0 {
		paths = args
	}

	fsc := files.NewFolderSearchConfig(flowRecursive, paths...)
	if len(flowExtensions) > 0 {
		fsc.SearchForExtensions(flowExtensions...)
	}
	if len(flowBlacklist) > 0 {
		fsc.AddToBlackList(flowBlacklist...)
	}
	if flowMinSize != "" {
		s, u := parseSize(flowMinSize)
		fsc.SetMinSize(files.SizeFromUnit(s, u))
	}
	if flowMaxSize != "" {
		s, u := parseSize(flowMaxSize)
		fsc.SetMaxSize(files.SizeFromUnit(s, u))
	}
	if flowLimit != "" {
		limit, parseErr := strconv.ParseUint(flowLimit, 10, 64)
		if parseErr != nil {
			return fmt.Errorf("invalid limit value %q: %w", flowLimit, parseErr)
		}
		fsc.SetLimit(limit)
	}
	if flowOffset != "" {
		offset, parseErr := strconv.ParseUint(flowOffset, 10, 64)
		if parseErr != nil {
			return fmt.Errorf("invalid offset value %q: %w", flowOffset, parseErr)
		}
		fsc.SetOffset(offset)
	}
	fsc.CollectDirs = false

	start = time.Now()

	spinner := ui.NewSpinner(locale.T("messages.progress.collecting"))
	items, err := files.CollectFiles(fsc)
	items, _ = files.Paginate(items, fsc)
	spinner.Finish()

	if err != nil {
		return fmt.Errorf("%s: %w", locale.T("messages.errors.collecting_files"), err)
	}

	if len(items) == 0 {
		ui.Warn(locale.T("messages.errors.no_files_found"))
	}

	pool, err := ants.NewPool(pool2.GetPoolSize(), ants.WithPreAlloc(true))
	if err != nil {
		return err
	}
	defer pool.Release()

	var pipeline *files.Pipeline
	if flowYamlFile != "" {
		pipeline, err = parseYamlPipeline(flowYamlFile, flowHeaders)
	} else {
		pipeline, err = parseInlinePipeline(flowInlineCmd)
	}

	if err != nil {
		return fmt.Errorf("pipeline error: %w", err)
	}

	ctx := &files.FlowContext{
		Files:        items,
		Vars:         make(map[string]string),
		ExportedKeys: make(map[string]struct{}),
		MU:           new(sync.RWMutex),
	}

	if flowLoadEnv {
		for _, e := range os.Environ() {
			pair := strings.SplitN(e, "=", 2)
			if len(pair) == 2 {
				ctx.Vars[pair[0]] = pair[1]
			}
		}
	}

	if pipeline.Env != nil {
		maps.Copy(ctx.Vars, pipeline.Env)
	}

	var currentBar *ui.ProgressBar
	var lastAction string
	var uiMu sync.Mutex

	progressFn := func(action string, current, total int) {
		uiMu.Lock()
		defer uiMu.Unlock()

		if flowYamlFile != "" {
			return
		}

		if currentBar == nil || action != lastAction {
			if currentBar != nil {
				currentBar.Finish()
				fmt.Println()
			}
			msg := fmt.Sprintf(locale.T("messages.progress.flow_step"), action)
			currentBar = ui.NewProgressBar(int64(total), msg)
			lastAction = action
		}
		currentBar.Add(1)
	}

	execCtx := context.Background()

	if len(pipeline.Nodes) > 0 {
		dagSpinner := ui.NewSpinner(locale.T("messages.progress.processing"))
		dm := files.NewDAGManager(pipeline.Nodes)
		err = dm.Execute(ctx, pool, progressFn)
		dagSpinner.Finish()
	} else if len(pipeline.Steps) > 0 {
		err = files.ExecuteSteps(execCtx, ctx, pipeline.Steps, pool, progressFn)
	}

	if currentBar != nil {
		currentBar.Finish()
		fmt.Println()
	}

	if err != nil {
		return fmt.Errorf("flow failed: %w", err)
	}

	recordedFiles = ctx.Stats.Files
	recordedBytes = ctx.Stats.Bytes

	ui.PrintStatsTable(map[string]string{
		locale.T("messages.labels.files"):   ui.FormatNumber(ctx.Stats.Files),
		locale.T("messages.labels.bytes"):   ui.FormatBytes(ctx.Stats.Bytes),
		locale.T("messages.labels.elapsed"): time.Since(start).Round(time.Millisecond).String(),
	})
	ui.Success(locale.T("messages.success.flow_completed"))

	return nil
}

// fetchFlowConfig retrieves a YAML configuration either from a local file or a remote HTTP endpoint.
func fetchFlowConfig(path string, customHeaders []string) ([]byte, error) {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		client := &http.Client{Timeout: 15 * time.Second}
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, path, nil)
		if err != nil {
			return nil, err
		}

		for _, h := range customHeaders {
			parts := strings.SplitN(h, ":", 2)
			if len(parts) == 2 {
				req.Header.Set(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
			}
		}

		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, fmt.Errorf("failed to fetch remote config: HTTP %d", resp.StatusCode)
		}

		return io.ReadAll(resp.Body)
	}

	return os.ReadFile(path)
}

// parseYamlPipeline deserializes a YAML configuration into a Pipeline structure.
func parseYamlPipeline(filepath string, customHeaders []string) (*files.Pipeline, error) {
	data, err := fetchFlowConfig(filepath, customHeaders)
	if err != nil {
		return nil, err
	}
	var p files.Pipeline
	err = yaml.Unmarshal(data, &p)
	return &p, err
}

func splitArgs(cmd string) []string {
	var parts []string
	var current strings.Builder
	var inQuote rune
	for _, r := range cmd {
		switch {
		case inQuote != 0:
			if r == inQuote {
				inQuote = 0
			} else {
				current.WriteRune(r)
			}
		case r == '"' || r == '\'':
			inQuote = r
		case unicode.IsSpace(r):
			if current.Len() > 0 {
				parts = append(parts, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}
	if current.Len() > 0 {
		parts = append(parts, current.String())
	}
	return parts
}

// parseInlinePipeline converts a linear string command into a Pipeline structure with steps.
func parseInlinePipeline(inline string) (*files.Pipeline, error) {
	p := &files.Pipeline{
		Env:   make(map[string]string),
		Steps: make([]files.PipelineStep, 0),
	}
	commands := strings.SplitSeq(inline, ";")

	for cmd := range commands {
		cmd = strings.TrimSpace(cmd)
		if cmd == "" {
			continue
		}

		parts := splitArgs(cmd)
		if len(parts) == 0 {
			continue
		}

		step := files.PipelineStep{
			Action: parts[0],
			Args:   make(map[string]string),
		}

		if step.Action == "var" {
			if len(parts) >= 2 {
				eqIdx := strings.Index(parts[1], "=")
				if eqIdx != -1 {
					step.Args["name"] = parts[1][:eqIdx]
					step.Args["value"] = parts[1][eqIdx+1:]
				} else if len(parts) >= 3 {
					step.Args["name"] = parts[1]
					step.Args["value"] = parts[2]
				}
			}
			p.Steps = append(p.Steps, step)
			continue
		}

		for i := 1; i < len(parts); i++ {
			arg := parts[i]
			if arg == "-d" || arg == "--dest" {
				if i+1 < len(parts) {
					step.Args["dest"] = parts[i+1]
					i++
				}
			} else if arg == "-w" || arg == "--rewrite" {
				step.Args["rewrite"] = "true"
			} else if arg == "--to" {
				if i+1 < len(parts) {
					step.Args["to"] = parts[i+1]
					i++
				}
			} else if arg == "-o" || arg == "--output" {
				if i+1 < len(parts) {
					step.Args["output"] = parts[i+1]
					i++
				}
			} else if arg == "--exec" {
				if i+1 < len(parts) {
					step.Args["exec"] = parts[i+1]
					i++
				}
			} else if arg == "--search" {
				if i+1 < len(parts) {
					step.Args["search"] = parts[i+1]
					i++
				}
			} else if arg == "--replace" {
				if i+1 < len(parts) {
					step.Args["replace"] = parts[i+1]
					i++
				}
			} else if arg == "--prefix" {
				if i+1 < len(parts) {
					step.Args["prefix"] = parts[i+1]
					i++
				}
			} else if arg == "--suffix" {
				if i+1 < len(parts) {
					step.Args["suffix"] = parts[i+1]
					i++
				}
			} else if arg == "--regex" {
				if i+1 < len(parts) {
					step.Args["regex"] = parts[i+1]
					i++
				}
			} else if arg == "--replace-regex" {
				if i+1 < len(parts) {
					step.Args["replace_regex"] = parts[i+1]
					i++
				}
			} else if arg == "--ext" {
				if i+1 < len(parts) {
					step.Args["ext"] = parts[i+1]
					i++
				}
			} else if arg == "-f" || arg == "--format" {
				if i+1 < len(parts) {
					step.Args["format"] = parts[i+1]
					i++
				}
			} else if arg == "-l" || arg == "--level" {
				if i+1 < len(parts) {
					step.Args["level"] = parts[i+1]
					i++
				}
			} else if arg == "-c" || arg == "--conflict" {
				if i+1 < len(parts) {
					step.Args["conflict"] = parts[i+1]
					i++
				}
			} else if arg == "-p" || arg == "--path" {
				if i+1 < len(parts) {
					base := ""
					if _, ok := step.Args["path"]; ok {
						base = step.Args["path"] + ","
					}
					step.Args["path"] = base + parts[i+1]
					i++
				}
			} else if arg == "--delete-source" {
				step.Args["delete_source"] = "true"
			} else if arg == "-r" || arg == "--recursive" {
				step.Args["recursive"] = "true"
			} else if arg == "-u" || arg == "--url" || arg == "--urls" {
				if i+1 < len(parts) {
					step.Args["url"] = parts[i+1]
					i++
				}
			} else if arg == "-m" || arg == "--method" {
				if i+1 < len(parts) {
					step.Args["method"] = parts[i+1]
					i++
				}
			} else if arg == "--retries" {
				if i+1 < len(parts) {
					step.Args["retries"] = parts[i+1]
					i++
				}
			} else if arg == "--retry-delay" {
				if i+1 < len(parts) {
					step.Args["retry_delay"] = parts[i+1]
					i++
				}
			} else if arg == "--timeout" {
				if i+1 < len(parts) {
					step.Args["timeout"] = parts[i+1]
					i++
				}
			} else if arg == "-H" || arg == "--header" {
				if i+1 < len(parts) {
					if step.Args["headers"] != "" {
						step.Args["headers"] += "," + parts[i+1]
					} else {
						step.Args["headers"] = parts[i+1]
					}
					i++
				}
			}
		}
		p.Steps = append(p.Steps, step)
	}
	return p, nil
}
