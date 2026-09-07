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
	extPaths      []string
	extRecursive  bool
	extExtensions []string
	extBlacklist  []string
	extTo         string
	extLimit      string
	extOffset     string
)

var extCmd = &cobra.Command{
	Use:   "ext [paths...]",
	Short: locale.T("commands.ext.short"),
	Long:  locale.T("commands.ext.long"),
	Args:  cobra.ArbitraryArgs,
	RunE:  runExt,
}

func init() {
	extCmd.Flags().StringSliceVarP(&extPaths, "path", "p", []string{"."}, locale.T("flags.path"))
	extCmd.Flags().BoolVarP(&extRecursive, "recursive", "r", false, locale.T("flags.recursive"))
	extCmd.Flags().StringSliceVarP(&extExtensions, "extensions", "e", nil, locale.T("flags.extensions"))
	extCmd.Flags().StringSliceVar(&extBlacklist, "blacklist", nil, locale.T("flags.blacklist"))
	extCmd.Flags().StringVar(&extTo, "to", "", locale.T("flags.to"))
	extCmd.Flags().StringVar(&extLimit, "limit", "", locale.T("flags.limit"))
	extCmd.Flags().StringVar(&extOffset, "offset", "", locale.T("flags.offset"))
	extCmd.MarkFlagRequired("to")
}

func runExt(cmd *cobra.Command, args []string) (err error) {
	start := time.Now()
	var recordedFiles, recordedBytes int64

	defer func() {
		telemetry.Record("ext", recordedFiles, recordedBytes, start, err)
	}()

	paths := extPaths
	if len(args) > 0 {
		paths = args
	}

	fsc := files.NewFolderSearchConfig(extRecursive, paths...)
	if len(extExtensions) > 0 {
		fsc.SearchForExtensions(extExtensions...)
	}
	if len(extBlacklist) > 0 {
		fsc.AddToBlackList(extBlacklist...)
	}
	if extLimit != "" {
		limit, err := strconv.ParseUint(extLimit, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid limit value %q: %w", extLimit, err)
		}
		fsc.SetLimit(limit)
	}
	if extOffset != "" {
		offset, err := strconv.ParseUint(extOffset, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid offset value %q: %w", extOffset, err)
		}
		fsc.SetOffset(offset)
	}
	fsc.CollectDirs = false

	start = time.Now()

	ui.Title(locale.T("commands.ext.short"))
	items, err := files.CollectFiles(fsc)
	items, amount := files.Paginate(items, fsc)

	if err != nil {
		return fmt.Errorf("%s: %w", locale.T("messages.errors.collecting_files"), err)
	}
	if len(items) == 0 {
		ui.Warn(locale.T("messages.errors.no_files_found"))
		return nil
	}

	bar := ui.NewProgressBar(int64(amount), locale.T("messages.progress.renaming"))

	pool, err := ants.NewPool(pool2.GetPoolSize(), ants.WithPreAlloc(true))
	if err != nil {
		return err
	}
	defer pool.Release()

	_, stats, err := files.ChangeExtension(items, extTo, pool, func() { bar.Add(1) })
	bar.Finish()

	if err != nil {
		return err
	}

	recordedFiles = stats.Files
	recordedBytes = stats.Bytes

	ui.PrintStatsTable(map[string]string{
		locale.T("messages.labels.files"):   ui.FormatNumber(stats.Files),
		locale.T("messages.labels.elapsed"): time.Since(start).Round(time.Millisecond).String(),
	})

	ui.Success(locale.T("messages.success.files_renamed"))

	return nil
}
