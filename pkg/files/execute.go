package files

import (
	"bytes"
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
	var stats TransferStats

	var wg sync.WaitGroup
	var firstError error
	var errorOnce sync.Once

	for _, item := range items {
		if item.IsDir {
			if onProgress != nil {
				onProgress()
			}
			continue
		}

		item := item
		wg.Add(1)
		err := pool.Submit(func() {
			defer wg.Done()

			if firstError != nil {
				return
			}

			absPath, _ := filepath.Abs(item.Path)
			var execStr string
			var cmd *exec.Cmd

			if runtime.GOOS == "windows" {
				escapedPath := strings.ReplaceAll(absPath, `"`, `""`)
				execStr = strings.ReplaceAll(cmdTemplate, "{}", fmt.Sprintf(`"%s"`, escapedPath))
				cmd = exec.Command("cmd", "/c", execStr)
			} else {
				escapedPath := strings.ReplaceAll(absPath, `'`, `'\''`)
				execStr = strings.ReplaceAll(cmdTemplate, "{}", fmt.Sprintf(`'%s'`, escapedPath))
				cmd = exec.Command("sh", "-c", execStr)
			}

			var stderr bytes.Buffer
			cmd.Stderr = &stderr

			if err := cmd.Run(); err != nil {
				errorOnce.Do(func() {
					if stderr.Len() > 0 {
						firstError = fmt.Errorf("error in file %s: %w (%s)", item.Name, err, strings.TrimSpace(stderr.String()))
					} else {
						firstError = fmt.Errorf("error in file %s: %w", item.Name, err)
					}
				})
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
			errorOnce.Do(func() { firstError = err })
			break
		}
	}

	wg.Wait()

	if firstError != nil {
		return nil, nil, firstError
	}

	return items, &stats, nil
}
