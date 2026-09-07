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
	cmdPaths      []string
	cmdRecursive  bool
	cmdExtensions []string
	cmdBlacklist  []string
	cmdExec       string
	cmdLimit      string
	cmdOffset     string
)

var cmdExecCmd = &cobra.Command{
	Use:   "cmd [paths...]",
	Short: locale.T("commands.cmd.short"),
	Long:  locale.T("commands.cmd.long"),
	Args:  cobra.ArbitraryArgs,
	RunE:  runCmd,
}

func init() {
	cmdExecCmd.Flags().StringSliceVarP(&cmdPaths, "path", "p", []string{"."}, locale.T("flags.path"))
	cmdExecCmd.Flags().BoolVarP(&cmdRecursive, "recursive", "r", false, locale.T("flags.recursive"))
	cmdExecCmd.Flags().StringSliceVarP(&cmdExtensions, "extensions", "e", nil, locale.T("flags.extensions"))
	cmdExecCmd.Flags().StringSliceVar(&cmdBlacklist, "blacklist", nil, locale.T("flags.blacklist"))
	cmdExecCmd.Flags().StringVar(&cmdExec, "exec", "", locale.T("flags.exec"))
	cmdExecCmd.Flags().StringVar(&cmdLimit, "limit", "", locale.T("flags.limit"))
	cmdExecCmd.Flags().StringVar(&cmdOffset, "offset", "", locale.T("flags.offset"))
	cmdExecCmd.MarkFlagRequired("exec")
}

func runCmd(cmd *cobra.Command, args []string) (err error) {
	start := time.Now()
	var recordedFiles, recordedBytes int64

	defer func() {
		telemetry.Record("cmd", recordedFiles, recordedBytes, start, err)
	}()

	paths := cmdPaths
	if len(args) > 0 {
		paths = args
	}

	fsc := files.NewFolderSearchConfig(cmdRecursive, paths...)
	if len(cmdExtensions) > 0 {
		fsc.SearchForExtensions(cmdExtensions...)
	}
	if len(cmdBlacklist) > 0 {
		fsc.AddToBlackList(cmdBlacklist...)
	}
	fsc.CollectDirs = false

	if cmdLimit != "" {
		limit, err := strconv.ParseUint(cmdLimit, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid limit value %q: %w", cmdLimit, err)
		}
		fsc.SetLimit(limit)
	}

	if cmdOffset != "" {
		offset, err := strconv.ParseUint(cmdOffset, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid offset value %q: %w", cmdOffset, err)
		}
		fsc.SetOffset(offset)
	}

	start = time.Now()

	ui.Title(locale.T("commands.cmd.short"))
	items, err := files.CollectFiles(fsc)
	items, amount := files.Paginate(items, fsc)

	if err != nil {
		return fmt.Errorf("%s: %w", locale.T("messages.errors.collecting_files"), err)
	}
	if len(items) == 0 {
		ui.Warn(locale.T("messages.errors.no_files_found"))
		return nil
	}

	bar := ui.NewProgressBar(int64(amount), locale.T("messages.progress.executing"))

	pool, err := ants.NewPool(pool2.GetPoolSize(), ants.WithPreAlloc(true))
	if err != nil {
		return err
	}
	defer pool.Release()

	_, stats, err := files.ExecuteCommandOnFiles(items, cmdExec, pool, func() { bar.Add(1) })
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

	ui.Success(locale.T("messages.success.cmd_executed"))

	return nil
}
