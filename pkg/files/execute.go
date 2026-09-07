package files

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/panjf2000/ants/v2"
)

// ExecuteCommandOnFiles executes a shell command per file. Context remains unchanged.
func ExecuteCommandOnFiles(items []FileInfo, cmdTemplate string, pool *ants.Pool, onProgress func()) ([]FileInfo, *TransferStats, error) {
	return ExecuteCommandOnFilesWithContext(context.Background(), items, cmdTemplate, pool, onProgress)
}

// ExecuteCommandOnFilesWithContext executes a shell command per file respecting context cancellation.
func ExecuteCommandOnFilesWithContext(ctx context.Context, items []FileInfo, cmdTemplate string, pool *ants.Pool, onProgress func()) ([]FileInfo, *TransferStats, error) {
	var stats TransferStats

	var wg sync.WaitGroup
	var errorMu sync.RWMutex
	var firstError error

	hasError := func() bool {
		errorMu.RLock()
		defer errorMu.RUnlock()
		return firstError != nil
	}

	setError := func(err error) {
		errorMu.Lock()
		defer errorMu.Unlock()
		if firstError == nil {
			firstError = err
		}
	}

	for _, item := range items {
		if item.IsDir {
			if onProgress != nil {
				onProgress()
			}
			continue
		}

		select {
		case <-ctx.Done():
			setError(ctx.Err())
			break
		default:
		}

		if hasError() {
			break
		}

		item := item
		wg.Add(1)
		err := pool.Submit(func() {
			defer wg.Done()

			if hasError() {
				return
			}

			select {
			case <-ctx.Done():
				setError(ctx.Err())
				return
			default:
			}

			absPath, _ := filepath.Abs(item.Path)
			var execStr string
			var cmd *exec.Cmd

			if runtime.GOOS == "windows" {
				escapedPath := strings.ReplaceAll(absPath, `"`, `""`)
				execStr = strings.ReplaceAll(cmdTemplate, "{}", fmt.Sprintf(`"%s"`, escapedPath))
				cmd = exec.CommandContext(ctx, "cmd", "/c", execStr)
			} else {
				escapedPath := strings.ReplaceAll(absPath, `'`, `'\''`)
				execStr = strings.ReplaceAll(cmdTemplate, "{}", fmt.Sprintf(`'%s'`, escapedPath))
				cmd = exec.CommandContext(ctx, "sh", "-c", execStr)
			}

			var stderr bytes.Buffer
			cmd.Stderr = &stderr

			if err := cmd.Run(); err != nil {
				if stderr.Len() > 0 {
					setError(fmt.Errorf("error in file %s: %w (%s)", item.Name, err, strings.TrimSpace(stderr.String())))
				} else {
					setError(fmt.Errorf("error in file %s: %w", item.Name, err))
				}
				return
			}

			atomic.AddInt64(&stats.Files, 1)
			atomic.AddInt64(&stats.Bytes, item.Size)

			if onProgress != nil {
				onProgress()
			}
		})
		if err != nil {
			wg.Done()
			setError(err)
			break
		}
	}

	wg.Wait()

	errorMu.RLock()
	retErr := firstError
	errorMu.RUnlock()

	if retErr != nil {
		return nil, nil, retErr
	}

	return items, &stats, nil
}
