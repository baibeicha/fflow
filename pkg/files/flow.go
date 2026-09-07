package files

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/panjf2000/ants/v2"
)

// ExecuteSteps processes a sequence of pipeline steps against the provided context.
func ExecuteSteps(execCtx context.Context, ctx *FlowContext, steps []PipelineStep, pool *ants.Pool, onProgress func(action string, current, total int)) error {
	for _, step := range steps {
		select {
		case <-execCtx.Done():
			return execCtx.Err()
		default:
		}

		args := make(map[string]string)
		for k, v := range step.Args {
			args[k] = interpolate(v, ctx.Vars)
		}

		total := len(ctx.Files)
		progressCount := 0
		var mu sync.Mutex

		onProg := func() {
			mu.Lock()
			progressCount++
			cur := progressCount
			mu.Unlock()
			if onProgress != nil {
				onProgress(step.Action, cur, total)
			}
		}

		var err error
		var stats *TransferStats
		var newFiles []FileInfo

		switch step.Action {
		case "copy":
			destDirs := strings.Split(args["dest"], ",")
			rewrite := args["rewrite"] == "true"
			suffix := getOptString(args["suffix"], "Copy")
			newFiles, stats, err = TransferFiles(ctx.Files, destDirs, false, rewrite, suffix, pool, onProg)
		case "move":
			destDirs := strings.Split(args["dest"], ",")
			rewrite := args["rewrite"] == "true"
			suffix := getOptString(args["suffix"], "")
			newFiles, stats, err = TransferFiles(ctx.Files, destDirs, true, rewrite, suffix, pool, onProg)
		case "delete":
			newFiles, stats, err = DeleteFiles(ctx.Files, pool, onProg)
		case "rename":
			if regexStr := args["regex"]; regexStr != "" {
				replace := args["replace_regex"]
				if replace == "" {
					replace = args["replace"]
				}
				newFiles, stats, err = RenameFilesRegex(ctx.Files, regexStr, replace, pool, onProg)
			} else {
				newFiles, stats, err = RenameFiles(ctx.Files, args["search"], args["replace"], args["prefix"], args["suffix"], pool, onProg)
			}
		case "ext":
			newFiles, stats, err = ChangeExtension(ctx.Files, args["to"], pool, onProg)
		case "zip":
			_, stats, err = CreateZip(ctx.Files, args["output"], onProg)
			if err == nil {
				if stat, statErr := os.Stat(args["output"]); statErr == nil {
					newFiles = []FileInfo{{
						Path:    args["output"],
						Name:    filepath.Base(args["output"]),
						ModTime: stat.ModTime().Unix(),
						Size:    stat.Size(),
						IsDir:   false,
					}}
				}
			}
		case "cmd":
			newFiles, stats, err = ExecuteCommandOnFilesWithContext(execCtx, ctx.Files, args["exec"], pool, onProg)
		case "filter":
			newFiles, stats, err = FilterFiles(ctx.Files, args, onProg)
		case "compress":
			var baseDirs []string
			if pathArg := args["path"]; pathArg != "" {
				baseDirs = strings.Split(pathArg, ",")
			}
			cfg := CompressConfig{
				Format:   getOptString(args["format"], "zip"),
				Output:   getOptString(args["output"], "archive.zip"),
				Level:    getOptString(args["level"], "default"),
				BaseDirs: getOptSlice(baseDirs, []string{"."}),
			}
			err = RunCompress(ctx, cfg, pool)
		case "extract":
			cfg := ExtractConfig{
				Dest:         getOptString(args["dest"], "."),
				Conflict:     getOptString(args["conflict"], "rename"),
				Recursive:    args["recursive"] == "true",
				DeleteSource: args["delete_source"] == "true",
			}
			err = RunExtract(ctx, cfg, pool)
		case "download":
			urlsStr := args["url"]
			if urlsStr == "" {
				urlsStr = args["urls"]
			}
			var urls []string
			if urlsStr != "" {
				urls = strings.Split(urlsStr, ",")
			}
			cfg := DownloadConfig{
				NetworkConfig: NetworkConfig{
					Method:     getOptString(args["method"], "GET"),
					Retries:    parseIntOr(args["retries"], 3),
					RetryDelay: parseDuration(args["retry_delay"], 2*time.Second),
					Timeout:    parseDuration(args["timeout"], 30*time.Second),
					Headers:    parseHeadersMap(args["headers"]),
				},
				URLs: urls,
				Dest: getOptString(args["dest"], "."),
			}
			err = RunDownloadWithContext(execCtx, ctx, cfg, pool)
		case "upload":
			cfg := UploadConfig{
				NetworkConfig: NetworkConfig{
					Method:     getOptString(args["method"], "PUT"),
					Retries:    parseIntOr(args["retries"], 3),
					RetryDelay: parseDuration(args["retry_delay"], 2*time.Second),
					Timeout:    parseDuration(args["timeout"], 30*time.Second),
					Headers:    parseHeadersMap(args["headers"]),
				},
				BaseURL: getOptString(args["url"], ""),
			}
			err = RunUploadWithContext(execCtx, ctx, cfg, pool)
		case "merge":
			output := getOptString(args["output"], "merged.txt")
			fast := args["fast"] == "true"
			cfg := &MergeConfig{
				IncludeFilePath: args["include_path"] == "true",
				IncludeFileName: getOptString(args["include_name"], "true") == "true",
				Separator:       args["separator"],
				CountLines:      getOptString(args["count_lines"], "true") == "true",
				CountWords:      args["count_words"] == "true",
				CountChars:      args["count_chars"] == "true",
				CountCharsNoSpc: args["count_chars_no_space"] == "true",
			}

			statsInfo, mergeErr := MergeFiles(ctx.Files, output, cfg, fast, onProg)
			if mergeErr != nil {
				return mergeErr
			}

			if stat, statErr := os.Stat(output); statErr == nil {
				newFiles = []FileInfo{{
					Path:    output,
					Name:    filepath.Base(output),
					Size:    stat.Size(),
					ModTime: stat.ModTime().Unix(),
					IsDir:   false,
				}}
			} else {
				newFiles = []FileInfo{}
			}

			if statsInfo != nil {
				stats = &TransferStats{Files: statsInfo.Files, Bytes: statsInfo.Bytes}
			}
		case "var":
			ctx.Vars[args["name"]] = args["value"]
			if step.Export {
				ctx.ExportedKeys[args["name"]] = struct{}{}
			}
			if onProgress != nil {
				onProgress("var", 1, 1)
			}
			continue
		default:
			return fmt.Errorf("unknown flow action: %s", step.Action)
		}

		if err != nil {
			return err
		}

		if stats != nil {
			ctx.Stats.Add(stats)
		}
		if newFiles != nil {
			ctx.Files = newFiles
		}

		if len(ctx.Files) == 0 && step.Action != "delete" && step.Action != "var" && step.Action != "download" && step.Action != "upload" {
			break
		}
	}

	return nil
}

// interpolate replaces variables in the template string using the provided context variables map.
func interpolate(val string, vars map[string]string) string {
	res := val
	for k, v := range vars {
		res = strings.ReplaceAll(res, "${"+k+"}", v)
	}
	return res
}

// parseDuration parses string duration natively.
func parseDuration(val string, def time.Duration) time.Duration {
	if val == "" {
		return def
	}
	d, err := time.ParseDuration(val)
	if err != nil {
		return def
	}
	return d
}

// getOptString falls back to the default value if target is empty.
func getOptString(val, def string) string {
	if val == "" {
		return def
	}
	return val
}

func getOptSlice[T any](slice, defaultVal []T) []T {
	if slice == nil || len(slice) == 0 {
		return defaultVal
	}
	return slice
}

// parseIntOr translates a string safely to int with fallback logic.
func parseIntOr(val string, def int) int {
	if val == "" {
		return def
	}
	v, err := strconv.Atoi(val)
	if err != nil {
		return def
	}
	return v
}

// parseHeadersMap expands a stringified header format into a clean dictionary.
func parseHeadersMap(val string) map[string]string {
	res := make(map[string]string)
	if val == "" {
		return res
	}
	parts := strings.SplitSeq(val, ",")
	for p := range parts {
		kv := strings.SplitN(p, ":", 2)
		if len(kv) == 2 {
			res[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
		}
	}
	return res
}
