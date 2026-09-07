package cli

import (
	"fmt"
	"strconv"
	"strings"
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
	statsPaths      []string
	statsRecursive  bool
	statsExtensions []string
	statsBlacklist  []string
	statsMinSize    string
	statsMaxSize    string
	statsCountLines bool
	statsCountWords bool
	statsCountChars bool
	statsCountNoSpc bool
	statsSortBy     []string
	statsLimit      string
	statsOffset     string
)

var statsCmd = &cobra.Command{
	Use:     "stats",
	Short:   locale.T("commands.stats.short"),
	Long:    locale.T("commands.stats.long"),
	Example: "",
	RunE:    runStats,
}

func init() {
	statsCmd.Flags().StringSliceVarP(&statsPaths, "path", "p", []string{"."}, locale.T("flags.path"))
	statsCmd.Flags().BoolVarP(&statsRecursive, "recursive", "r", false, locale.T("flags.recursive"))
	statsCmd.Flags().StringSliceVarP(&statsExtensions, "extensions", "e", nil, locale.T("flags.extensions"))
	statsCmd.Flags().StringSliceVar(&statsBlacklist, "blacklist", nil, locale.T("flags.blacklist"))
	statsCmd.Flags().StringVar(&statsMinSize, "min-size", "", locale.T("flags.min_size"))
	statsCmd.Flags().StringVar(&statsMaxSize, "max-size", "", locale.T("flags.max_size"))
	statsCmd.Flags().BoolVar(&statsCountLines, "count-lines", true, locale.T("flags.count_lines"))
	statsCmd.Flags().BoolVar(&statsCountWords, "count-words", true, locale.T("flags.count_words"))
	statsCmd.Flags().BoolVar(&statsCountChars, "count-chars", false, locale.T("flags.count_chars"))
	statsCmd.Flags().BoolVar(&statsCountNoSpc, "count-chars-no-space", false, locale.T("flags.count_chars_no_space"))
	statsCmd.Flags().StringSliceVar(&statsSortBy, "sort-by", []string{"name:asc"}, locale.T("flags.sort_by"))
	statsCmd.Flags().StringVar(&statsLimit, "limit", "", locale.T("flags.limit"))
	statsCmd.Flags().StringVar(&statsOffset, "offset", "", locale.T("flags.offset"))
}

func runStats(cmd *cobra.Command, args []string) (err error) {
	start := time.Now()
	var recordedFiles, recordedBytes int64

	defer func() {
		telemetry.Record("stats", recordedFiles, recordedBytes, start, err)
	}()

	ui.Title(locale.T("commands.stats.short"))

	paths := statsPaths
	if len(args) > 0 {
		paths = args
	}

	fsc := files.NewFolderSearchConfig(statsRecursive, paths...)

	if len(statsExtensions) > 0 {
		fsc.SearchForExtensions(statsExtensions...)
	}

	if len(statsBlacklist) > 0 {
		fsc.AddToBlackList(statsBlacklist...)
	}

	if statsMinSize != "" {
		size, unit, err := parseSizeStrict(statsMinSize)
		if err != nil {
			return fmt.Errorf("invalid min-size: %w", err)
		}
		fsc.SetMinSize(files.SizeFromUnit(size, unit))
	}
	if statsMaxSize != "" {
		size, unit, err := parseSizeStrict(statsMaxSize)
		if err != nil {
			return fmt.Errorf("invalid max-size: %w", err)
		}
		fsc.SetMaxSize(files.SizeFromUnit(size, unit))
	}
	if statsLimit != "" {
		limit, err := strconv.ParseUint(statsLimit, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid limit value %q: %w", statsLimit, err)
		}
		fsc.SetLimit(limit)
	}
	if statsOffset != "" {
		offset, err := strconv.ParseUint(statsOffset, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid offset value %q: %w", statsOffset, err)
		}
		fsc.SetOffset(offset)
	}

	statsCfg := &files.StatsConfig{
		CountLines:      statsCountLines,
		CountWords:      statsCountWords,
		CountChars:      statsCountChars,
		CountCharsNoSpc: statsCountNoSpc,
	}

	sorter := files.BuildSorter(statsSortBy)

	start = time.Now()

	spinner := ui.NewSpinner(locale.T("messages.progress.collecting"))
	fileInfos, err := files.CollectFiles(fsc)
	fileInfos, amount := files.Paginate(fileInfos, fsc)
	spinner.Finish()

	if err != nil {
		return fmt.Errorf("%s: %w", locale.T("messages.errors.calculating_stats"), err)
	}

	if len(fileInfos) == 0 {
		ui.Warn(locale.T("messages.errors.no_files_found"))
		return nil
	}

	sorter.SortFiles(fileInfos)

	bar := ui.NewProgressBar(int64(amount), locale.T("messages.progress.calculating_stats"))

	pool, err := ants.NewPool(pool2.GetPoolSize(), ants.WithPreAlloc(true))
	if err != nil {
		return err
	}
	defer pool.Release()

	stats, err := files.CalculateStats(fileInfos, statsCfg, pool, func() {
		bar.Add(1)
	})
	bar.Finish()

	if err != nil {
		return fmt.Errorf(locale.T("messages.errors.calculating_stats"), err)
	}

	if stats.Files == 0 {
		ui.Warn(locale.T("messages.errors.no_files_found"))
		return nil
	}

	recordedFiles = stats.Files
	recordedBytes = stats.Bytes

	ui.Success(fmt.Sprintf(locale.T("messages.success.files_found"), stats.Files))

	elapsed := time.Since(start)
	printStatsResult(stats, elapsed)

	return nil
}

func printStatsResult(stats *files.FileStats, elapsed time.Duration) {
	ui.PrintSection(locale.T("messages.results.stats_title"))

	data := map[string]string{
		locale.T("messages.labels.files"):   ui.FormatNumber(stats.Files),
		locale.T("messages.labels.bytes"):   ui.FormatBytes(stats.Bytes),
		locale.T("messages.labels.elapsed"): elapsed.Round(time.Millisecond).String(),
	}

	if statsCountLines {
		data[locale.T("messages.labels.lines")] = ui.FormatNumber(stats.Lines)
	}
	if statsCountWords {
		data[locale.T("messages.labels.words")] = ui.FormatNumber(stats.Words)
	}
	if statsCountChars {
		data[locale.T("messages.labels.characters")] = ui.FormatNumber(stats.Characters)
	}
	if statsCountNoSpc {
		data[locale.T("messages.labels.characters_no_space")] = ui.FormatNumber(stats.CharactersNoSpace)
	}

	ui.PrintStatsTable(data)
	ui.Success(locale.T("messages.success.stats_collected"))
}

func parseSize(s string) (int64, string) {
	val, unit, _ := parseSizeStrict(s)
	return val, unit
}

func parseSizeStrict(s string) (int64, string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return 0, "", nil
	}

	unitIdx := -1
	hasDot := false
	for i, c := range s {
		if c == '.' && !hasDot {
			hasDot = true
			continue
		}
		if c < '0' || c > '9' {
			unitIdx = i
			break
		}
	}

	if unitIdx == -1 {
		val, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return 0, "", fmt.Errorf("invalid size number: %q", s)
		}
		return int64(val), "", nil
	}

	val, err := strconv.ParseFloat(s[:unitIdx], 64)
	if err != nil {
		return 0, "", fmt.Errorf("invalid size number: %q", s[:unitIdx])
	}
	unit := strings.TrimSpace(s[unitIdx:])

	var multiplier float64 = 1
	switch unit {
	case "b":
		multiplier = 1
	case "k", "kb":
		multiplier = 1024
	case "m", "mb":
		multiplier = 1024 * 1024
	case "g", "gb":
		multiplier = 1024 * 1024 * 1024
	case "t", "tb":
		multiplier = 1024 * 1024 * 1024 * 1024
	case "p", "pb":
		multiplier = 1024 * 1024 * 1024 * 1024 * 1024
	default:
		return 0, "", fmt.Errorf("unknown size unit: %q", unit)
	}

	return int64(val * multiplier), "b", nil
}
