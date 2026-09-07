package cli

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/baibeicha/fflow/internal/fflow/locale"
	"github.com/baibeicha/fflow/internal/fflow/ui"
	"github.com/baibeicha/fflow/pkg/files"
	"github.com/baibeicha/fflow/pkg/telemetry"
	"github.com/panjf2000/ants/v2"
	"github.com/spf13/cobra"
)

var (
	netRetries    int
	netRetryDelay time.Duration
	netTimeout    time.Duration
	netHeaders    []string

	downloadDest    string
	downloadMethod  string
	uploadMethod    string
	uploadRecursive bool
)

var downloadCmd = &cobra.Command{
	Use:   "download [urls_or_file]",
	Short: locale.T("commands.download.short"),
	Long:  locale.T("commands.download.long"),
	Args:  cobra.ExactArgs(1),
	RunE:  runDownload,
}

var uploadCmd = &cobra.Command{
	Use:   "upload [base_url] [paths...]",
	Short: locale.T("commands.upload.short"),
	Long:  locale.T("commands.upload.long"),
	Args:  cobra.MinimumNArgs(1),
	RunE:  runUpload,
}

func init() {
	downloadCmd.Flags().StringVarP(&downloadDest, "dest", "d", ".", locale.T("flags.dest"))
	downloadCmd.Flags().StringVarP(&downloadMethod, "method", "m", "GET", locale.T("flags.method"))
	downloadCmd.Flags().IntVar(&netRetries, "retries", 3, locale.T("flags.retries"))
	downloadCmd.Flags().DurationVar(&netRetryDelay, "retry-delay", 2*time.Second, locale.T("flags.retry_delay"))
	downloadCmd.Flags().DurationVar(&netTimeout, "timeout", 30*time.Second, locale.T("flags.timeout"))
	downloadCmd.Flags().StringSliceVarP(&netHeaders, "header", "H", nil, locale.T("flags.header"))

	uploadCmd.Flags().StringVarP(&uploadMethod, "method", "m", "PUT", locale.T("flags.method"))
	uploadCmd.Flags().BoolVarP(&uploadRecursive, "recursive", "r", false, locale.T("flags.recursive"))
	uploadCmd.Flags().IntVar(&netRetries, "retries", 3, locale.T("flags.retries"))
	uploadCmd.Flags().DurationVar(&netRetryDelay, "retry-delay", 2*time.Second, locale.T("flags.retry_delay"))
	uploadCmd.Flags().DurationVar(&netTimeout, "timeout", 30*time.Second, locale.T("flags.timeout"))
	uploadCmd.Flags().StringSliceVarP(&netHeaders, "header", "H", nil, locale.T("flags.header"))
}

// parseURLInput processes a string input into a slice of URLs from commas or a file.
func parseURLInput(input string) ([]string, error) {
	if _, err := os.Stat(input); err == nil {
		content, err := os.ReadFile(input)
		if err != nil {
			return nil, err
		}
		var urls []string
		for line := range strings.SplitSeq(string(content), "\n") {
			line = strings.TrimSpace(line)
			if line != "" {
				urls = append(urls, line)
			}
		}
		return urls, nil
	}
	var urls []string
	for u := range strings.SplitSeq(input, ",") {
		u = strings.TrimSpace(u)
		if u != "" {
			urls = append(urls, u)
		}
	}
	return urls, nil
}

// parseHeaders processes CLI string slice into a map of HTTP headers.
func parseHeaders(input []string) map[string]string {
	headers := make(map[string]string)
	for _, h := range input {
		parts := strings.SplitN(h, ":", 2)
		if len(parts) == 2 {
			headers[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}
	return headers
}

// runDownload executes the robust parallel download command.
func runDownload(cmd *cobra.Command, args []string) (err error) {
	start := time.Now()
	var recordedFiles, recordedBytes int64
	defer func() {
		telemetry.Record("download", recordedFiles, recordedBytes, start, err)
	}()

	urls, err := parseURLInput(args[0])
	if err != nil {
		return err
	}

	if len(urls) == 0 {
		ui.Warn(locale.T("messages.errors.no_urls_found"))
		return nil
	}

	pool, err := ants.NewPool(ants.DefaultAntsPoolSize)
	if err != nil {
		return err
	}
	defer pool.Release()

	ctx := &files.FlowContext{
		Files: make([]files.FileInfo, 0),
	}

	cfg := files.DownloadConfig{
		NetworkConfig: files.NetworkConfig{
			Method:     downloadMethod,
			Retries:    netRetries,
			RetryDelay: netRetryDelay,
			Timeout:    netTimeout,
			Headers:    parseHeaders(netHeaders),
		},
		URLs: urls,
		Dest: downloadDest,
	}

	ui.Title(locale.T("commands.download.short"))
	spinner := ui.NewSpinner(locale.T("messages.progress.downloading"))

	err = files.RunDownload(ctx, cfg, pool)
	spinner.Finish()

	if err != nil {
		return fmt.Errorf(locale.T("messages.errors.download_failed")+": %w", err)
	}

	recordedFiles = int64(len(ctx.Files))
	for _, f := range ctx.Files {
		recordedBytes += f.Size
	}

	ui.Success(locale.T("messages.success.downloaded"))
	return nil
}

// runUpload executes the stream-based robust parallel upload command.
func runUpload(cmd *cobra.Command, args []string) (err error) {
	start := time.Now()
	var recordedFiles, recordedBytes int64
	defer func() {
		telemetry.Record("upload", recordedFiles, recordedBytes, start, err)
	}()

	baseURL := args[0]
	paths := args[1:]
	if len(paths) == 0 {
		paths = []string{"."}
	}

	fsc := files.NewFolderSearchConfig(uploadRecursive, paths...)
	items, err := files.CollectFiles(fsc)
	if err != nil {
		return fmt.Errorf(locale.T("messages.errors.collecting_files")+": %w", err)
	}
	if len(items) == 0 {
		ui.Warn(locale.T("messages.errors.no_files_found"))
		return nil
	}

	pool, err := ants.NewPool(ants.DefaultAntsPoolSize)
	if err != nil {
		return err
	}
	defer pool.Release()

	ctx := &files.FlowContext{
		Files: items,
	}

	cfg := files.UploadConfig{
		NetworkConfig: files.NetworkConfig{
			Method:     uploadMethod,
			Retries:    netRetries,
			RetryDelay: netRetryDelay,
			Timeout:    netTimeout,
			Headers:    parseHeaders(netHeaders),
		},
		BaseURL: baseURL,
	}

	ui.Title(locale.T("commands.upload.short"))
	spinner := ui.NewSpinner(locale.T("messages.progress.uploading"))

	err = files.RunUpload(ctx, cfg, pool)
	spinner.Finish()

	if err != nil {
		return fmt.Errorf(locale.T("messages.errors.upload_failed")+": %w", err)
	}

	recordedFiles = int64(len(ctx.Files))
	for _, f := range ctx.Files {
		recordedBytes += f.Size
	}

	ui.Success(locale.T("messages.success.uploaded"))
	return nil
}
