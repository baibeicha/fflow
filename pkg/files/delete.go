package files

import (
	"os"
	"sort"
	"sync"
	"sync/atomic"

	"github.com/panjf2000/ants/v2"
)

// DeleteFiles deletes provided files concurrently and safely removes resulting empty directories.
func DeleteFiles(items []FileInfo, pool *ants.Pool, onProgress func()) ([]FileInfo, *TransferStats, error) {
	var stats TransferStats
	var wg sync.WaitGroup
	var firstError error
	var errorOnce sync.Once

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
		item := item
		wg.Add(1)

		err := pool.Submit(func() {
			defer wg.Done()

			if firstError != nil {
				return
			}

			if err := os.Remove(item.Path); err != nil && !os.IsNotExist(err) {
				errorOnce.Do(func() { firstError = err })
				return
			}

			atomic.AddInt64(&stats.Files, 1)
			atomic.AddInt64(&stats.Bytes, item.Size)

			if onProgress != nil {
				onProgress()
			}
		})

		if err != nil {
			return nil, nil, err
		}
	}

	wg.Wait()

	if firstError != nil {
		return nil, nil, firstError
	}

	sort.Slice(dirsToDelete, func(i, j int) bool {
		return len(dirsToDelete[i].Path) > len(dirsToDelete[j].Path)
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
