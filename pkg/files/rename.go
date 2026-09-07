package files

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/panjf2000/ants/v2"
)

// RenameFilesRegex renames files by given regex and returns their updated metadata.
func RenameFilesRegex(items []FileInfo, regexStr, replace string, pool *ants.Pool, onProgress func()) ([]FileInfo, *TransferStats, error) {
	var stats TransferStats

	newFiles := make([]FileInfo, len(items))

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

	re, err := regexp.Compile(regexStr)
	if err != nil {
		return nil, nil, err
	}

	for idx, item := range items {
		if item.IsDir {
			if onProgress != nil {
				onProgress()
			}
			continue
		}

		if hasError() {
			break
		}

		idx := idx
		item := item

		wg.Add(1)
		err := pool.Submit(func() {
			defer wg.Done()

			if hasError() {
				return
			}

			dir := filepath.Dir(item.Path)
			ext := filepath.Ext(item.Name)
			base := strings.TrimSuffix(item.Name, ext)

			newName := re.ReplaceAllString(base, replace) + ext
			newPath := filepath.Join(dir, newName)

			mutated := item
			if item.Path != newPath {
				safePath := getUniqueDestPath(dir, newName, "", false)
				if err := os.Rename(item.Path, safePath); err != nil {
					setError(err)
					return
				}
				mutated.Path = safePath
				mutated.Name = filepath.Base(safePath)
			}

			newFiles[idx] = mutated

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

	return newFiles, &stats, nil
}

// RenameFiles renames files and returns their updated metadata.
func RenameFiles(items []FileInfo, search, replace, prefix, suffix string, pool *ants.Pool, onProgress func()) ([]FileInfo, *TransferStats, error) {
	var stats TransferStats

	newFiles := make([]FileInfo, len(items))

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

	for idx, item := range items {
		if item.IsDir {
			if onProgress != nil {
				onProgress()
			}
			continue
		}

		if hasError() {
			break
		}

		idx := idx
		item := item

		wg.Add(1)
		err := pool.Submit(func() {
			defer wg.Done()

			if hasError() {
				return
			}

			dir := filepath.Dir(item.Path)
			ext := filepath.Ext(item.Name)
			base := strings.TrimSuffix(item.Name, ext)

			if search != "" {
				base = strings.ReplaceAll(base, search, replace)
			}

			newName := prefix + base + suffix + ext
			newPath := filepath.Join(dir, newName)

			mutated := item
			if item.Path != newPath {
				safePath := getUniqueDestPath(dir, newName, "", false)
				if err := os.Rename(item.Path, safePath); err != nil {
					setError(err)
					return
				}
				mutated.Path = safePath
				mutated.Name = filepath.Base(safePath)
			}

			newFiles[idx] = mutated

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

	return newFiles, &stats, nil
}

// ChangeExtension changes the extension of files and returns updated metadata.
func ChangeExtension(items []FileInfo, newExt string, pool *ants.Pool, onProgress func()) ([]FileInfo, *TransferStats, error) {
	if newExt != "" && !strings.HasPrefix(newExt, ".") {
		newExt = "." + newExt
	}

	var stats TransferStats
	newFiles := make([]FileInfo, len(items))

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

	for idx, item := range items {
		if item.IsDir {
			if onProgress != nil {
				onProgress()
			}
			continue
		}

		if hasError() {
			break
		}

		idx := idx
		item := item

		wg.Add(1)
		err := pool.Submit(func() {
			defer wg.Done()

			if hasError() {
				return
			}

			dir := filepath.Dir(item.Path)
			oldExt := filepath.Ext(item.Name)
			base := strings.TrimSuffix(item.Name, oldExt)
			newName := base + newExt
			newPath := filepath.Join(dir, newName)

			mutated := item
			if item.Path != newPath {
				safePath := getUniqueDestPath(dir, newName, "", false)
				if err := os.Rename(item.Path, safePath); err != nil {
					setError(err)
					return
				}
				mutated.Path = safePath
				mutated.Name = filepath.Base(safePath)
			}

			newFiles[idx] = mutated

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

	return newFiles, &stats, nil
}
