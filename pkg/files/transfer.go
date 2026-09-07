package files

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/panjf2000/ants/v2"
)

var dirCache sync.Map

// ClearDirCache clears the internal cache of created directories.
func ClearDirCache() {
	dirCache.Range(func(key, value any) bool {
		dirCache.Delete(key)
		return true
	})
}

func makeDirAll(dir, relDir string) (string, error) {
	targetDir := filepath.Join(dir, relDir)
	if _, ok := dirCache.Load(targetDir); ok {
		return targetDir, nil
	}
	if err := os.MkdirAll(targetDir, os.ModePerm); err != nil {
		return targetDir, err
	}
	dirCache.Store(targetDir, struct{}{})
	return targetDir, nil
}

// TransferFiles copies or moves files to destination directories.
func TransferFiles(items []FileInfo, destDirs []string, isMove bool, rewrite bool, copySuffix string, pool *ants.Pool, onProgress func()) ([]FileInfo, *TransferStats, error) {
	var stats TransferStats

	newFiles := make([]FileInfo, len(items))

	for _, dir := range destDirs {
		if err := os.MkdirAll(dir, os.ModePerm); err != nil {
			return nil, nil, fmt.Errorf("failed to create destination directory %s: %w", dir, err)
		}
	}

	var wg sync.WaitGroup
	var errorMu sync.Mutex
	var firstError error
	var errorOnce sync.Once

	for idx, item := range items {
		if item.IsDir {
			if onProgress != nil {
				onProgress()
			}
			continue
		}

		idx := idx
		item := item

		wg.Add(1)
		err := pool.Submit(func() {
			defer wg.Done()

			errorMu.Lock()
			hasError := firstError != nil
			errorMu.Unlock()
			if hasError {
				return
			}

			defer func() {
				if onProgress != nil {
					onProgress()
				}
			}()

			src := item.Path
			filename := item.Name
			size := item.Size
			relDir := item.RelDir

			var mutated FileInfo

			if isMove && len(destDirs) == 1 {
				targetDir, err := makeDirAll(destDirs[0], relDir)
				if err != nil {
					errorMu.Lock()
					errorOnce.Do(func() { firstError = err })
					errorMu.Unlock()
					return
				}

				dst := getUniqueDestPath(targetDir, filename, copySuffix, rewrite)
				if absSrc, _ := filepath.Abs(src); absSrc != getAbs(dst) {
					if err := moveFile(src, dst); err != nil {
						errorMu.Lock()
						errorOnce.Do(func() { firstError = err })
						errorMu.Unlock()
						return
					}
					atomic.AddInt64(&stats.Files, 1)
					atomic.AddInt64(&stats.Bytes, size)
				}

				mutated = item
				mutated.Path = dst
				mutated.Name = filepath.Base(dst)
			} else {
				successCount := 0
				var firstValidDst string

				for _, dir := range destDirs {
					targetDir, err := makeDirAll(dir, relDir)
					if err != nil {
						errorMu.Lock()
						errorOnce.Do(func() { firstError = err })
						errorMu.Unlock()
						return
					}

					dst := getUniqueDestPath(targetDir, filename, copySuffix, rewrite)
					if absSrc, _ := filepath.Abs(src); absSrc == getAbs(dst) {
						successCount++
						continue
					}

					if err := copyFile(src, dst); err != nil {
						errorMu.Lock()
						errorOnce.Do(func() { firstError = err })
						errorMu.Unlock()
						return
					}

					if firstValidDst == "" {
						firstValidDst = dst
					}

					atomic.AddInt64(&stats.Files, 1)
					atomic.AddInt64(&stats.Bytes, size)
					successCount++
				}

				if isMove && successCount == len(destDirs) {
					if err := os.Remove(src); err != nil {
						errorMu.Lock()
						errorOnce.Do(func() { firstError = err })
						errorMu.Unlock()
						return
					}
				}

				if isMove && firstValidDst != "" {
					mutated = item
					mutated.Path = firstValidDst
					mutated.Name = filepath.Base(firstValidDst)
				} else {
					mutated = item
				}
			}

			newFiles[idx] = mutated
		})
		if err != nil {
			wg.Done()
			errorMu.Lock()
			errorOnce.Do(func() { firstError = err })
			errorMu.Unlock()
			break
		}
	}

	wg.Wait()

	errorMu.Lock()
	err := firstError
	errorMu.Unlock()
	if err != nil {
		return nil, nil, err
	}

	return newFiles, &stats, nil
}

func getAbs(path string) string {
	abs, _ := filepath.Abs(path)
	return abs
}

func getUniqueDestPath(destDir, filename, suffix string, rewrite bool) string {
	target := filepath.Join(destDir, filename)

	if rewrite {
		return target
	}

	if _, err := os.Stat(target); os.IsNotExist(err) {
		return target
	}

	ext := filepath.Ext(filename)
	base := strings.TrimSuffix(filename, ext)

	suffix = strings.TrimSpace(suffix)
	var label string
	if suffix != "" {
		label = " " + suffix
	}

	if label != "" {
		target = filepath.Join(destDir, fmt.Sprintf("%s%s%s", base, label, ext))
		if _, err := os.Stat(target); os.IsNotExist(err) {
			return target
		}
	}

	for counter := 1; counter < 100000; counter++ {
		target = filepath.Join(destDir, fmt.Sprintf("%s%s (%d)%s", base, label, counter, ext))
		if _, err := os.Stat(target); os.IsNotExist(err) {
			return target
		}
	}
	return target
}

var transferBufPool = sync.Pool{
	New: func() any {
		return new(make([]byte, 64*1024))
	},
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	info, err := in.Stat()
	if err != nil {
		return err
	}

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	defer out.Close()

	bufPtr := transferBufPool.Get().(*[]byte)
	_, copyErr := io.CopyBuffer(out, in, *bufPtr)
	transferBufPool.Put(bufPtr)
	if copyErr != nil {
		return copyErr
	}

	_ = os.Chtimes(dst, info.ModTime(), info.ModTime())
	return nil
}

func moveFile(src, dst string) error {
	err := os.Rename(src, dst)
	if err != nil {
		if copyErr := copyFile(src, dst); copyErr != nil {
			return fmt.Errorf("move failed: %w", copyErr)
		}
		return os.Remove(src)
	}
	return nil
}
