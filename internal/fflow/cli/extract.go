package cli

import (
	"fmt"
	"strconv"
	"time"

	"github.com/baibeicha/fflow/internal/fflow/locale"
	"github.com/baibeicha/fflow/internal/fflow/ui"
	"github.com/baibeicha/fflow/pkg/files"
	pool2 "github.com/baibeicha/fflow/pkg/pool"
	"github.com/baibeicha/fflow/pkg/telemetry"
	"github.com/panjf2000/ants/v2"
	"github.com/spf13/cobra"
)

var (
	extractPaths        []string
	extractRecursive    bool
	extractExtensions   []string
	extractBlacklist    []string
	extractDest         string
	extractConflict     string
	extractDeep         bool
	extractDeleteSource bool
	extractMinSize      string
	extractMaxSize      string
	extractLimit        string
	extractOffset       string
)

var extractCmd = &cobra.Command{
	Use:   "extract [paths...]",
	Short: locale.T("commands.extract.short"),
	Long:  locale.T("commands.extract.long"),
	Args:  cobra.ArbitraryArgs,
	RunE:  runExtract,
}

func init() {
	extractCmd.Flags().StringSliceVarP(&extractPaths, "path", "p", []string{"."}, locale.T("flags.path"))
	extractCmd.Flags().BoolVarP(&extractRecursive, "recursive", "r", false, locale.T("flags.recursive"))
	extractCmd.Flags().StringSliceVarP(&extractExtensions, "extensions", "e", nil, locale.T("flags.extensions"))
	extractCmd.Flags().StringSliceVar(&extractBlacklist, "blacklist", nil, locale.T("flags.blacklist"))
	extractCmd.Flags().StringVarP(&extractDest, "dest", "d", ".", locale.T("flags.dest"))
	extractCmd.Flags().StringVarP(&extractConflict, "conflict", "c", "rename", locale.T("flags.conflict"))
	extractCmd.Flags().BoolVarP(&extractDeep, "deep", "D", false, locale.T("flags.deep_extract"))
	extractCmd.Flags().BoolVar(&extractDeleteSource, "delete-source", false, locale.T("flags.delete_source"))
	extractCmd.Flags().StringVar(&extractMinSize, "min-size", "", locale.T("flags.min_size"))
	extractCmd.Flags().StringVar(&extractMaxSize, "max-size", "", locale.T("flags.max_size"))
	extractCmd.Flags().StringVar(&extractLimit, "limit", "", locale.T("flags.limit"))
	extractCmd.Flags().StringVar(&extractOffset, "offset", "", locale.T("flags.offset"))
}

// runExtract executes the extract command, collecting archives and delegating to the files package for expansion.
func runExtract(cmd *cobra.Command, args []string) (err error) {
	start := time.Now()
	var recordedFiles, recordedBytes int64

	defer func() {
		telemetry.Record("extract", recordedFiles, recordedBytes, start, err)
	}()

	paths := extractPaths
	if len(args) > 0 {
		paths = args
	}

	fsc := files.NewFolderSearchConfig(extractRecursive, paths...)
	if len(extractExtensions) > 0 {
		fsc.SearchForExtensions(extractExtensions...)
	}
	if len(extractBlacklist) > 0 {
		fsc.AddToBlackList(extractBlacklist...)
	}
	if extractMinSize != "" {
		size, unit, err := parseSizeStrict(extractMinSize)
		if err != nil {
			return fmt.Errorf("invalid min-size: %w", err)
		}
		fsc.SetMinSize(files.SizeFromUnit(size, unit))
	}
	if extractMaxSize != "" {
		size, unit, err := parseSizeStrict(extractMaxSize)
		if err != nil {
			return fmt.Errorf("invalid max-size: %w", err)
		}
		fsc.SetMaxSize(files.SizeFromUnit(size, unit))
	}
	if extractLimit != "" {
		limit, err := strconv.ParseUint(extractLimit, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid limit value %q: %w", extractLimit, err)
		}
		fsc.SetLimit(limit)
	}
	if extractOffset != "" {
		offset, err := strconv.ParseUint(extractOffset, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid offset value %q: %w", extractOffset, err)
		}
		fsc.SetOffset(offset)
	}
	fsc.CollectDirs = false

	ui.Title(locale.T("commands.extract.short"))
	spinner := ui.NewSpinner(locale.T("messages.progress.collecting"))

	items, err := files.CollectFiles(fsc)
	items, _ = files.Paginate(items, fsc)
	spinner.Finish()

	if err != nil {
		return fmt.Errorf("%s: %w", locale.T("messages.errors.collecting_files"), err)
	}
	if len(items) == 0 {
		ui.Warn(locale.T("messages.errors.no_files_found"))
		return nil
	}

	pool, err := ants.NewPool(pool2.GetPoolSize(), ants.WithPreAlloc(true))
	if err != nil {
		return err
	}
	defer pool.Release()

	ctx := &files.FlowContext{
		Files: items,
	}

	cfg := files.ExtractConfig{
		Dest:         extractDest,
		Conflict:     extractConflict,
		Recursive:    extractDeep,
		DeleteSource: extractDeleteSource,
	}

	actionSpinner := ui.NewSpinner(locale.T("messages.progress.extracting"))
	err = files.RunExtract(ctx, cfg, pool)
	actionSpinner.Finish()

	if err != nil {
		return err
	}

	for _, item := range ctx.Files {
		recordedFiles++
		recordedBytes += item.Size
	}

	ui.PrintStatsTable(map[string]string{
		locale.T("messages.labels.files"):   ui.FormatNumber(recordedFiles),
		locale.T("messages.labels.bytes"):   ui.FormatBytes(recordedBytes),
		locale.T("messages.labels.elapsed"): time.Since(start).Round(time.Millisecond).String(),
	})

	ui.Success(locale.T("messages.success.archive_extracted"))

	return nil
}
