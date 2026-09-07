package cli

import (
	"fmt"
	"strconv"
	"time"

	pool2 "github.com/baibeicha/fflow/pkg/pool"
	"github.com/baibeicha/fflow/pkg/telemetry"
	"github.com/panjf2000/ants/v2"
	"github.com/spf13/cobra"

	"github.com/baibeicha/fflow/internal/fflow/locale"
	"github.com/baibeicha/fflow/internal/fflow/ui"
	"github.com/baibeicha/fflow/pkg/files"
)

var (
	copyPaths      []string
	copyDests      []string
	copyRewrite    bool
	copyRecursive  bool
	copyExtensions []string
	copyBlacklist  []string
	copyMinSize    string
	copyMaxSize    string
	copyLimit      string
	copyOffset     string
)

var copyCmd = &cobra.Command{
	Use:     "copy [paths...]",
	Short:   locale.T("commands.copy.short"),
	Long:    locale.T("commands.copy.long"),
	Example: "fflow copy -r -e .txt --dest ./backup1 --dest ./backup2",
	Args:    cobra.ArbitraryArgs,
	RunE:    runCopy,
}

func init() {
	defaultPaths := []string{"."}

	copyCmd.Flags().StringSliceVarP(&copyPaths, "path", "p", defaultPaths, locale.T("flags.path"))
	copyCmd.Flags().StringSliceVarP(&copyDests, "dest", "d", []string{"."}, locale.T("flags.dest"))
	copyCmd.Flags().BoolVar(&copyRewrite, "rewrite", false, locale.T("flags.rewrite"))
	copyCmd.Flags().BoolVarP(&copyRecursive, "recursive", "r", false, locale.T("flags.recursive"))
	copyCmd.Flags().StringSliceVarP(&copyExtensions, "extensions", "e", nil, locale.T("flags.extensions"))
	copyCmd.Flags().StringSliceVar(&copyBlacklist, "blacklist", nil, locale.T("flags.blacklist"))
	copyCmd.Flags().StringVar(&copyMinSize, "min-size", "", locale.T("flags.min_size"))
	copyCmd.Flags().StringVar(&copyMaxSize, "max-size", "", locale.T("flags.max_size"))
	copyCmd.Flags().StringVar(&copyLimit, "limit", "", locale.T("flags.limit"))
	copyCmd.Flags().StringVar(&copyOffset, "offset", "", locale.T("flags.offset"))
}

func runCopy(cmd *cobra.Command, args []string) (err error) {
	start := time.Now()
	var recordedFiles, recordedBytes int64

	defer func() {
		telemetry.Record("copy", recordedFiles, recordedBytes, start, err)
	}()

	pathsToSearch := copyPaths
	if len(args) > 0 {
		pathsToSearch = args
	}

	ui.Title(locale.T("commands.copy.short"))
	spinner := ui.NewSpinner(locale.T("messages.progress.collecting"))

	fsc := files.NewFolderSearchConfig(copyRecursive, pathsToSearch...)
	if len(copyExtensions) > 0 {
		fsc.SearchForExtensions(copyExtensions...)
	}
	if len(copyBlacklist) > 0 {
		fsc.AddToBlackList(copyBlacklist...)
	}
	if copyMinSize != "" {
		size, unit, err := parseSizeStrict(copyMinSize)
		if err != nil {
			return fmt.Errorf("invalid min-size: %w", err)
		}
		fsc.SetMinSize(files.SizeFromUnit(size, unit))
	}
	if copyMaxSize != "" {
		size, unit, err := parseSizeStrict(copyMaxSize)
		if err != nil {
			return fmt.Errorf("invalid max-size: %w", err)
		}
		fsc.SetMaxSize(files.SizeFromUnit(size, unit))
	}
	if copyLimit != "" {
		limit, err := strconv.ParseUint(copyLimit, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid limit value %q: %w", copyLimit, err)
		}
		fsc.SetLimit(limit)
	}
	if copyOffset != "" {
		offset, err := strconv.ParseUint(copyOffset, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid offset value %q: %w", copyOffset, err)
		}
		fsc.SetOffset(offset)
	}

	fsc.CollectDirs = false
	items, err := files.CollectFiles(fsc)
	items, amount := files.Paginate(items, fsc)
	spinner.Finish()

	if err != nil {
		return fmt.Errorf("%s: %w", locale.T("messages.errors.collecting_files"), err)
	}
	if len(items) == 0 {
		ui.Warn(locale.T("messages.errors.no_files_found"))
		return nil
	}

	start = time.Now()
	bar := ui.NewProgressBar(int64(amount), locale.T("messages.progress.copying"))
	suffix := locale.T("messages.labels.copy_suffix")

	pool, err := ants.NewPool(pool2.GetPoolSize(), ants.WithPreAlloc(true))
	if err != nil {
		return err
	}
	defer pool.Release()

	_, stats, err := files.TransferFiles(items, copyDests, false, copyRewrite, suffix, pool, func() {
		bar.Add(1)
	})
	bar.Finish()

	if err != nil {
		return fmt.Errorf(locale.T("messages.errors.transfer_failed"), err)
	}

	recordedFiles = stats.Files
	recordedBytes = stats.Bytes

	elapsed := time.Since(start)

	ui.PrintSection(locale.T("messages.results.copy_title"))

	data := map[string]string{
		locale.T("messages.labels.files"):   ui.FormatNumber(stats.Files),
		locale.T("messages.labels.bytes"):   ui.FormatBytes(stats.Bytes),
		locale.T("messages.labels.elapsed"): elapsed.Round(time.Millisecond).String(),
	}
	ui.PrintStatsTable(data)

	ui.Success(locale.T("messages.success.files_copied"))

	return nil
}
