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
	renPaths        []string
	renRecursive    bool
	renExtensions   []string
	renBlacklist    []string
	renSearch       string
	renReplace      string
	renPrefix       string
	renSuffix       string
	renMinSize      string
	renMaxSize      string
	renLimit        string
	renOffset       string
	renRegex        string
	renReplaceRegex string
)

var renameCmd = &cobra.Command{
	Use:   "rename [paths...]",
	Short: locale.T("commands.rename.short"),
	Long:  locale.T("commands.rename.long"),
	Args:  cobra.ArbitraryArgs,
	RunE:  runRename,
}

func init() {
	renameCmd.Flags().StringSliceVarP(&renPaths, "path", "p", []string{"."}, locale.T("flags.path"))
	renameCmd.Flags().BoolVarP(&renRecursive, "recursive", "r", false, locale.T("flags.recursive"))
	renameCmd.Flags().StringSliceVarP(&renExtensions, "extensions", "e", nil, locale.T("flags.extensions"))
	renameCmd.Flags().StringSliceVar(&renBlacklist, "blacklist", nil, locale.T("flags.blacklist"))
	renameCmd.Flags().StringVar(&renSearch, "search", "", locale.T("flags.search"))
	renameCmd.Flags().StringVar(&renReplace, "replace", "", locale.T("flags.replace"))
	renameCmd.Flags().StringVar(&renPrefix, "prefix", "", locale.T("flags.prefix"))
	renameCmd.Flags().StringVar(&renSuffix, "suffix", "", locale.T("flags.suffix"))
	renameCmd.Flags().StringVar(&renMinSize, "min-size", "", locale.T("flags.min_size"))
	renameCmd.Flags().StringVar(&renMaxSize, "max-size", "", locale.T("flags.max_size"))
	renameCmd.Flags().StringVar(&renLimit, "limit", "", locale.T("flags.limit"))
	renameCmd.Flags().StringVar(&renOffset, "offset", "", locale.T("flags.offset"))
	renameCmd.Flags().StringVar(&renRegex, "regex", "", locale.T("flags.regex"))
	renameCmd.Flags().StringVar(&renReplaceRegex, "replace-regex", "", locale.T("flags.replace-regex"))
}

func runRename(cmd *cobra.Command, args []string) (err error) {
	start := time.Now()
	var recordedFiles, recordedBytes int64

	defer func() {
		telemetry.Record("rename", recordedFiles, recordedBytes, start, err)
	}()

	paths := renPaths
	if len(args) > 0 {
		paths = args
	}

	fsc := files.NewFolderSearchConfig(renRecursive, paths...)
	if len(renExtensions) > 0 {
		fsc.SearchForExtensions(renExtensions...)
	}
	if len(renBlacklist) > 0 {
		fsc.AddToBlackList(renBlacklist...)
	}

	if renMinSize != "" {
		size, unit, err := parseSizeStrict(renMinSize)
		if err != nil {
			return fmt.Errorf("invalid min-size: %w", err)
		}
		fsc.SetMinSize(files.SizeFromUnit(size, unit))
	}
	if renMaxSize != "" {
		size, unit, err := parseSizeStrict(renMaxSize)
		if err != nil {
			return fmt.Errorf("invalid max-size: %w", err)
		}
		fsc.SetMaxSize(files.SizeFromUnit(size, unit))
	}

	if renLimit != "" {
		limit, err := strconv.ParseUint(renLimit, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid limit value %q: %w", renLimit, err)
		}
		fsc.SetLimit(limit)
	}

	if renOffset != "" {
		offset, err := strconv.ParseUint(renOffset, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid offset value %q: %w", renOffset, err)
		}
		fsc.SetOffset(offset)
	}

	fsc.CollectDirs = false

	ui.Title(locale.T("commands.rename.short"))
	items, err := files.CollectFiles(fsc)
	items, amount := files.Paginate(items, fsc)

	if err != nil {
		return fmt.Errorf("%s: %w", locale.T("messages.errors.collecting_files"), err)
	}
	if len(items) == 0 {
		ui.Warn(locale.T("messages.errors.no_files_found"))
		return nil
	}

	start = time.Now()
	bar := ui.NewProgressBar(int64(amount), locale.T("messages.progress.renaming"))

	pool, err := ants.NewPool(pool2.GetPoolSize(), ants.WithPreAlloc(true))
	if err != nil {
		return err
	}
	defer pool.Release()

	var stats *files.TransferStats
	if renRegex != "" {
		replace := renReplaceRegex
		if replace == "" {
			replace = renReplace
		}
		_, stats, err = files.RenameFilesRegex(items, renRegex, replace, pool, func() { bar.Add(1) })
	} else {
		_, stats, err = files.RenameFiles(items, renSearch, renReplace, renPrefix, renSuffix, pool, func() { bar.Add(1) })
	}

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
