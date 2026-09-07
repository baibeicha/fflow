package files

import (
	"context"
	"fmt"
	"hash/fnv"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/panjf2000/ants/v2"
)

var networkBufPool = sync.Pool{
	New: func() any {
		return new(make([]byte, 64*1024))
	},
}

var errWriteLimitExceeded = fmt.Errorf("write limit exceeded")

// limitWriter wraps an io.Writer and returns an error when the write limit is exceeded.
type limitWriter struct {
	w       io.Writer
	limit   int64
	written int64
}

func (lw *limitWriter) Write(p []byte) (int, error) {
	if lw.written+int64(len(p)) > lw.limit {
		return 0, errWriteLimitExceeded
	}
	n, err := lw.w.Write(p)
	lw.written += int64(n)
	return n, err
}

// createHTTPClient builds an http.Client optimized for streaming with idle timeouts.
func createHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			DialContext:           (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: timeout,
		},
	}
}

// shouldRetry evaluates if the HTTP status code warrants a new request attempt.
func shouldRetry(statusCode int) bool {
	if statusCode == 0 {
		return true
	}
	if statusCode >= 500 && statusCode <= 599 {
		return true
	}
	if statusCode == http.StatusTooManyRequests {
		return true
	}
	return false
}

// calculateBackoff computes the exponential backoff duration safely.
func calculateBackoff(baseDelay time.Duration, attempt int) time.Duration {
	return baseDelay * time.Duration(1<<uint(attempt))
}

// extractFilename determines the final filename from headers, URL, or a sequential counter.
func extractFilename(resp *http.Response, targetURL string, counter *uint64) string {
	if cd := resp.Header.Get("Content-Disposition"); cd != "" {
		if _, params, err := mime.ParseMediaType(cd); err == nil && params["filename"] != "" {
			return filepath.Base(params["filename"])
		}
	}

	if parsed, err := url.Parse(targetURL); err == nil {
		base := path.Base(parsed.Path)
		if base != "" && base != "." && base != "/" {
			return base
		}
	}

	idx := atomic.AddUint64(counter, 1)
	return fmt.Sprintf("downloaded_file_%d", idx)
}

// detectContentType sniffs the first bytes of a file to resolve its MIME type.
func detectContentType(filePath string) string {
	ext := filepath.Ext(filePath)
	if mimeType := mime.TypeByExtension(ext); mimeType != "" {
		return mimeType
	}

	f, err := os.Open(filePath)
	if err != nil {
		return "application/octet-stream"
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, _ := f.Read(buf)
	if n == 0 {
		return "application/octet-stream"
	}

	return http.DetectContentType(buf[:n])
}

// RunDownload acts as a DAG generator, fetching files via HTTP into the FlowContext safely.
func RunDownload(ctx *FlowContext, cfg DownloadConfig, pool *ants.Pool) error {
	return RunDownloadWithContext(context.Background(), ctx, cfg, pool)
}

// RunDownloadWithContext performs downloads with context cancellation.
func RunDownloadWithContext(execCtx context.Context, ctx *FlowContext, cfg DownloadConfig, pool *ants.Pool) error {
	if err := os.MkdirAll(cfg.Dest, 0755); err != nil {
		return err
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error
	var counter uint64

	newFiles := make([]FileInfo, 0, len(cfg.URLs))
	client := createHTTPClient(cfg.Timeout)
	var submitErr error

	for idx, rawURL := range cfg.URLs {
		select {
		case <-execCtx.Done():
			mu.Lock()
			if firstErr == nil {
				firstErr = execCtx.Err()
				ctx.LastError = execCtx.Err().Error()
			}
			mu.Unlock()
			return execCtx.Err()
		default:
		}

		wg.Add(1)
		targetURL := rawURL
		jobIndex := idx

		err := pool.Submit(func() {
			defer wg.Done()

			fi, err := downloadSingle(execCtx, client, targetURL, cfg, jobIndex, &counter)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				if firstErr == nil {
					firstErr = err
					ctx.LastError = err.Error()
				}
				return
			}
			newFiles = append(newFiles, *fi)
		})

		if err != nil {
			wg.Done()
			mu.Lock()
			if firstErr == nil {
				firstErr = err
			}
			mu.Unlock()
			submitErr = err
			break
		}
	}

	wg.Wait()

	if submitErr != nil {
		return submitErr
	}

	if firstErr != nil {
		return firstErr
	}

	ctx.Files = append(ctx.Files, newFiles...)
	return nil
}

// downloadSingle performs a robust download of a single URL with range support and retries.
func downloadSingle(execCtx context.Context, client *http.Client, targetURL string, cfg DownloadConfig, jobIndex int, counter *uint64) (*FileInfo, error) {
	maxAttempts := cfg.Retries
	if maxAttempts <= 0 {
		maxAttempts = 1
	}

	hash := fnv.New64a()
	hash.Write(fmt.Appendf(nil, "%s_%d", targetURL, jobIndex))
	tmpPath := filepath.Join(cfg.Dest, fmt.Sprintf(".%x.fflow_tmp", hash.Sum64()))

	var finalName string
	var finalPath string

	for attempt := 0; attempt <= maxAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(calculateBackoff(cfg.RetryDelay, attempt-1))
		}

		req, err := http.NewRequestWithContext(execCtx, cfg.Method, targetURL, nil)
		if err != nil {
			return nil, err
		}

		for k, v := range cfg.Headers {
			req.Header.Set(k, v)
		}

		var downloadedBytes int64
		stat, err := os.Stat(tmpPath)
		if err == nil {
			downloadedBytes = stat.Size()
			if downloadedBytes > 0 {
				req.Header.Set("Range", fmt.Sprintf("bytes=%d-", downloadedBytes))
			}
		}

		resp, err := client.Do(req)
		if err != nil {
			if attempt == maxAttempts {
				os.Remove(tmpPath)
				return nil, err
			}
			continue
		}

		if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized {
			resp.Body.Close()
			os.Remove(tmpPath)
			return nil, fmt.Errorf("fatal status: %d", resp.StatusCode)
		}

		if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable {
			resp.Body.Close()
			os.Remove(tmpPath)
			continue
		}

		if resp.StatusCode >= 400 && shouldRetry(resp.StatusCode) {
			resp.Body.Close()
			if attempt == maxAttempts {
				os.Remove(tmpPath)
				return nil, fmt.Errorf("failed after retries, status: %d", resp.StatusCode)
			}
			continue
		}

		if finalName == "" {
			finalName = extractFilename(resp, targetURL, counter)
			finalPath = filepath.Join(cfg.Dest, finalName)
		}

		contentLength := resp.ContentLength
		if cfg.MaxSize > 0 && contentLength > 0 && downloadedBytes+contentLength > cfg.MaxSize {
			resp.Body.Close()
			os.Remove(tmpPath)
			return nil, fmt.Errorf("file size exceeds maximum allowed size of %d bytes", cfg.MaxSize)
		}

		flags := os.O_CREATE | os.O_WRONLY
		if resp.StatusCode == http.StatusPartialContent {
			flags |= os.O_APPEND
		} else {
			flags |= os.O_TRUNC
		}

		f, err := os.OpenFile(tmpPath, flags, 0644)
		if err != nil {
			resp.Body.Close()
			return nil, err
		}

		var copyErr error
		bufPtr := networkBufPool.Get().(*[]byte)
		if cfg.MaxSize > 0 {
			limit := cfg.MaxSize
			if resp.StatusCode == http.StatusPartialContent {
				limit -= downloadedBytes
			}
			_, copyErr = io.CopyBuffer(&limitWriter{w: f, limit: limit}, resp.Body, *bufPtr)
		} else {
			_, copyErr = io.CopyBuffer(f, resp.Body, *bufPtr)
		}
		networkBufPool.Put(bufPtr)

		f.Close()
		resp.Body.Close()

		if copyErr == errWriteLimitExceeded {
			os.Remove(tmpPath)
			return nil, fmt.Errorf("downloaded content exceeds maximum allowed size of %d bytes", cfg.MaxSize)
		}
		if copyErr != nil {
			if attempt == maxAttempts {
				os.Remove(tmpPath)
				return nil, copyErr
			}
			continue
		}

		if err := os.Rename(tmpPath, finalPath); err != nil {
			return nil, err
		}

		stat, _ = os.Stat(finalPath)
		return &FileInfo{
			Path:    finalPath,
			Name:    finalName,
			Size:    stat.Size(),
			ModTime: stat.ModTime().Unix(),
			IsDir:   false,
		}, nil
	}

	return nil, fmt.Errorf("max retries exceeded for %s", targetURL)
}

// RunUpload streams the files in the context to a remote endpoint without consuming excess memory.
func RunUpload(ctx *FlowContext, cfg UploadConfig, pool *ants.Pool) error {
	return RunUploadWithContext(context.Background(), ctx, cfg, pool)
}

// RunUploadWithContext streams files with context cancellation.
func RunUploadWithContext(execCtx context.Context, ctx *FlowContext, cfg UploadConfig, pool *ants.Pool) error {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error
	var failedFile *FileInfo

	client := createHTTPClient(cfg.Timeout)

	for _, item := range ctx.Files {
		if item.IsDir {
			continue
		}

		select {
		case <-execCtx.Done():
			mu.Lock()
			if firstErr == nil {
				firstErr = execCtx.Err()
				ctx.LastError = execCtx.Err().Error()
			}
			mu.Unlock()
			return execCtx.Err()
		default:
		}

		wg.Add(1)
		fileItem := item

		err := pool.Submit(func() {
			defer wg.Done()

			err := uploadSingle(execCtx, client, fileItem, cfg)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				if firstErr == nil {
					firstErr = err
					failedFile = &fileItem
					ctx.LastError = err.Error()
					ctx.FailedFile = failedFile
				}
			}
		})

		if err != nil {
			wg.Done()
			mu.Lock()
			if firstErr == nil {
				firstErr = err
			}
			mu.Unlock()
			break
		}
	}

	wg.Wait()

	if firstErr != nil {
		return firstErr
	}

	return nil
}

// uploadSingle manages the O(1) memory streaming of a single file to a destination endpoint with retry logic and context timeouts.
func uploadSingle(execCtx context.Context, client *http.Client, item FileInfo, cfg UploadConfig) error {
	maxAttempts := cfg.Retries
	if maxAttempts <= 0 {
		maxAttempts = 1
	}

	baseURL := strings.TrimSuffix(cfg.BaseURL, "/")
	encodedName := url.PathEscape(item.Name)
	targetURL := fmt.Sprintf("%s/%s", baseURL, encodedName)
	contentType := detectContentType(item.Path)

	for attempt := 0; attempt <= maxAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(calculateBackoff(cfg.RetryDelay, attempt-1))
		}

		file, err := os.Open(item.Path)
		if err != nil {
			return err
		}

		stat, statErr := file.Stat()
		contentLength := item.Size
		if statErr == nil {
			contentLength = stat.Size()
		}

		ctx, cancel := context.WithTimeout(execCtx, cfg.Timeout)
		req, err := http.NewRequestWithContext(ctx, cfg.Method, targetURL, file)
		if err != nil {
			file.Close()
			cancel()
			return err
		}

		req.ContentLength = contentLength
		req.Header.Set("Content-Type", contentType)
		for k, v := range cfg.Headers {
			req.Header.Set(k, v)
		}

		resp, err := client.Do(req)
		if err != nil {
			file.Close()
			cancel()
			if attempt == maxAttempts {
				return err
			}
			continue
		}

		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		file.Close()
		cancel()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return nil
		}

		if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized {
			return fmt.Errorf("fatal status: %d", resp.StatusCode)
		}

		if attempt == maxAttempts {
			return fmt.Errorf("failed after retries, status: %d", resp.StatusCode)
		}
	}

	return fmt.Errorf("max retries exceeded for %s", item.Name)
}
