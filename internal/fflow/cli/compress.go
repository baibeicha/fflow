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
	compressPaths      []string
	compressRecursive  bool
	compressExtensions []string
	compressBlacklist  []string
	compressOutput     string
	compressFormat     string
	compressLevel      string
	compressMinSize    string
	compressMaxSize    string
	compressLimit      string
	compressOffset     string
)

var compressCmd = &cobra.Command{
	Use:   "compress [paths...]",
	Short: locale.T("commands.compress.short"),
	Long:  locale.T("commands.compress.long"),
	Args:  cobra.ArbitraryArgs,
	RunE:  runCompress,
}

func init() {
	compressCmd.Flags().StringSliceVarP(&compressPaths, "path", "p", []string{"."}, locale.T("flags.path"))
	compressCmd.Flags().BoolVarP(&compressRecursive, "recursive", "r", false, locale.T("flags.recursive"))
	compressCmd.Flags().StringSliceVarP(&compressExtensions, "extensions", "e", nil, locale.T("flags.extensions"))
	compressCmd.Flags().StringSliceVar(&compressBlacklist, "blacklist", nil, locale.T("flags.blacklist"))
	compressCmd.Flags().StringVarP(&compressOutput, "output", "o", "archive.zip", locale.T("flags.output"))
	compressCmd.Flags().StringVarP(&compressFormat, "format", "f", "zip", locale.T("flags.format"))
	compressCmd.Flags().StringVarP(&compressLevel, "level", "l", "fast", locale.T("flags.level"))
	compressCmd.Flags().StringVar(&compressMinSize, "min-size", "", locale.T("flags.min_size"))
	compressCmd.Flags().StringVar(&compressMaxSize, "max-size", "", locale.T("flags.max_size"))
	compressCmd.Flags().StringVar(&compressLimit, "limit", "", locale.T("flags.limit"))
	compressCmd.Flags().StringVar(&compressOffset, "offset", "", locale.T("flags.offset"))
}

// runCompress executes the compress command, collecting files and delegating to the files package.
func runCompress(cmd *cobra.Command, args []string) (err error) {
	start := time.Now()
	var recordedFiles, recordedBytes int64

	defer func() {
		telemetry.Record("compress", recordedFiles, recordedBytes, start, err)
	}()

	paths := compressPaths
	if len(args) > 0 {
		paths = args
	}

	fsc := files.NewFolderSearchConfig(compressRecursive, paths...)
	if len(compressExtensions) > 0 {
		fsc.SearchForExtensions(compressExtensions...)
	}
	if len(compressBlacklist) > 0 {
		fsc.AddToBlackList(compressBlacklist...)
	}
	if compressMinSize != "" {
		size, unit, err := parseSizeStrict(compressMinSize)
		if err != nil {
			return fmt.Errorf("invalid min-size: %w", err)
		}
		fsc.SetMinSize(files.SizeFromUnit(size, unit))
	}
	if compressMaxSize != "" {
		size, unit, err := parseSizeStrict(compressMaxSize)
		if err != nil {
			return fmt.Errorf("invalid max-size: %w", err)
		}
		fsc.SetMaxSize(files.SizeFromUnit(size, unit))
	}
	if compressLimit != "" {
		limit, err := strconv.ParseUint(compressLimit, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid limit value %q: %w", compressLimit, err)
		}
		fsc.SetLimit(limit)
	}
	if compressOffset != "" {
		offset, err := strconv.ParseUint(compressOffset, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid offset value %q: %w", compressOffset, err)
		}
		fsc.SetOffset(offset)
	}
	fsc.CollectDirs = false

	ui.Title(locale.T("commands.compress.short"))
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

	for _, item := range items {
		recordedFiles++
		recordedBytes += item.Size
	}

	pool, err := ants.NewPool(pool2.GetPoolSize(), ants.WithPreAlloc(true))
	if err != nil {
		return err
	}
	defer pool.Release()

	ctx := &files.FlowContext{
		Files: items,
	}

	cfg := files.CompressConfig{
		Format:   compressFormat,
		Output:   compressOutput,
		Level:    compressLevel,
		BaseDirs: compressPaths,
	}

	actionSpinner := ui.NewSpinner(locale.T("messages.progress.compressing"))
	err = files.RunCompress(ctx, cfg, pool)
	actionSpinner.Finish()

	if err != nil {
		return err
	}

	ui.PrintStatsTable(map[string]string{
		locale.T("messages.labels.files"):   ui.FormatNumber(recordedFiles),
		locale.T("messages.labels.bytes"):   ui.FormatBytes(recordedBytes),
		locale.T("messages.labels.elapsed"): time.Since(start).Round(time.Millisecond).String(),
	})

	ui.Success(locale.T("messages.success.archive_created"))

	return nil
}
