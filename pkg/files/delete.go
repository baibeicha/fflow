package files

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/panjf2000/ants/v2"
)

// DeleteFiles deletes provided files concurrently and safely removes resulting empty directories.
func DeleteFiles(items []FileInfo, pool *ants.Pool, onProgress func()) ([]FileInfo, *TransferStats, error) {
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

	var filesToDelete []FileInfo
	var dirsToDelete []FileInfo

	for _, item := range items {
		if item.IsDir {
			dirsToDelete = append(dirsToDelete, item)
		} else {
			filesToDelete = append(filesToDelete, item)
		}
	}

	for _, item := range filesToDelete {
		if hasError() {
			break
		}

		wg.Add(1)

		err := pool.Submit(func() {
			defer wg.Done()

			if hasError() {
				return
			}

			if err := os.Remove(item.Path); err != nil && !os.IsNotExist(err) {
				setError(err)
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

	sort.Slice(dirsToDelete, func(i, j int) bool {
		slashI := filepath.ToSlash(filepath.Clean(dirsToDelete[i].Path))
		slashJ := filepath.ToSlash(filepath.Clean(dirsToDelete[j].Path))
		depthI := strings.Count(slashI, "/")
		depthJ := strings.Count(slashJ, "/")
		if depthI != depthJ {
			return depthI > depthJ
		}
		return len(slashI) > len(slashJ)
	})

	for _, dir := range dirsToDelete {
		err := os.Remove(dir.Path)
		if err == nil {
			atomic.AddInt64(&stats.Files, 1)
		}

		if onProgress != nil {
			onProgress()
		}
	}

	return nil, &stats, nil
}
