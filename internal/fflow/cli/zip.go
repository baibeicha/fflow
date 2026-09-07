package cli

import (
	"fmt"
	"strconv"
	"time"

	"github.com/baibeicha/fflow/pkg/telemetry"
	"github.com/spf13/cobra"

	"github.com/baibeicha/fflow/internal/fflow/locale"
	"github.com/baibeicha/fflow/internal/fflow/ui"
	"github.com/baibeicha/fflow/pkg/files"
)

var (
	zipPaths      []string
	zipRecursive  bool
	zipExtensions []string
	zipBlacklist  []string
	zipOutput     string
	zipMinSize    string
	zipMaxSize    string
	zipLimit      string
	zipOffset     string
)

var zipCmd = &cobra.Command{
	Use:   "zip [paths...]",
	Short: locale.T("commands.zip.short"),
	Long:  locale.T("commands.zip.long"),
	Args:  cobra.ArbitraryArgs,
	RunE:  runZip,
}

func init() {
	zipCmd.Flags().StringSliceVarP(&zipPaths, "path", "p", []string{"."}, locale.T("flags.path"))
	zipCmd.Flags().BoolVarP(&zipRecursive, "recursive", "r", false, locale.T("flags.recursive"))
	zipCmd.Flags().StringSliceVarP(&zipExtensions, "extensions", "e", nil, locale.T("flags.extensions"))
	zipCmd.Flags().StringSliceVar(&zipBlacklist, "blacklist", nil, locale.T("flags.blacklist"))
	zipCmd.Flags().StringVarP(&zipOutput, "output", "o", "archive.zip", locale.T("flags.output"))
	zipCmd.Flags().StringVar(&zipMinSize, "min-size", "", locale.T("flags.min_size"))
	zipCmd.Flags().StringVar(&zipMaxSize, "max-size", "", locale.T("flags.max_size"))
	zipCmd.Flags().StringVar(&zipLimit, "limit", "", locale.T("flags.limit"))
	zipCmd.Flags().StringVar(&zipOffset, "offset", "", locale.T("flags.offset"))
}

func runZip(cmd *cobra.Command, args []string) (err error) {
	start := time.Now()
	var recordedFiles, recordedBytes int64

	defer func() {
		telemetry.Record("zip", recordedFiles, recordedBytes, start, err)
	}()

	paths := zipPaths
	if len(args) > 0 {
		paths = args
	}

	fsc := files.NewFolderSearchConfig(zipRecursive, paths...)
	if len(zipExtensions) > 0 {
		fsc.SearchForExtensions(zipExtensions...)
	}
	if len(zipBlacklist) > 0 {
		fsc.AddToBlackList(zipBlacklist...)
	}
	if zipMinSize != "" {
		size, unit, err := parseSizeStrict(zipMinSize)
		if err != nil {
			return fmt.Errorf("invalid min-size: %w", err)
		}
		fsc.SetMinSize(files.SizeFromUnit(size, unit))
	}
	if zipMaxSize != "" {
		size, unit, err := parseSizeStrict(zipMaxSize)
		if err != nil {
			return fmt.Errorf("invalid max-size: %w", err)
		}
		fsc.SetMaxSize(files.SizeFromUnit(size, unit))
	}
	if zipLimit != "" {
		limit, err := strconv.ParseUint(zipLimit, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid limit value %q: %w", zipLimit, err)
		}
		fsc.SetLimit(limit)
	}
	if zipOffset != "" {
		offset, err := strconv.ParseUint(zipOffset, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid offset value %q: %w", zipOffset, err)
		}
		fsc.SetOffset(offset)
	}
	fsc.CollectDirs = false

	start = time.Now()

	ui.Title(locale.T("commands.zip.short"))
	items, err := files.CollectFiles(fsc)
	items, amount := files.Paginate(items, fsc)

	if err != nil {
		return fmt.Errorf("%s: %w", locale.T("messages.errors.collecting_files"), err)
	}
	if len(items) == 0 {
		ui.Warn(locale.T("messages.errors.no_files_found"))
		return nil
	}

	bar := ui.NewProgressBar(int64(amount), locale.T("messages.progress.zipping"))

	_, stats, err := files.CreateZip(items, zipOutput, func() { bar.Add(1) })
	bar.Finish()

	if err != nil {
		return err
	}

	recordedFiles = stats.Files
	recordedBytes = stats.Bytes

	ui.PrintStatsTable(map[string]string{
		locale.T("messages.labels.files"):   ui.FormatNumber(stats.Files),
		locale.T("messages.labels.bytes"):   ui.FormatBytes(stats.Bytes),
		locale.T("messages.labels.elapsed"): time.Since(start).Round(time.Millisecond).String(),
	})

	ui.Success(locale.T("messages.success.archive_created"))

	return nil
}
