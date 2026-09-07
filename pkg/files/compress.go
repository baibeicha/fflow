package files

import (
	"archive/tar"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/klauspost/compress/flate"
	"github.com/klauspost/compress/zip"
	"github.com/klauspost/compress/zstd"
	"github.com/panjf2000/ants/v2"
)

var bufPool = sync.Pool{
	New: func() any {
		return new(make([]byte, 32*1024))
	},
}

// RunCompress executes the compression step based on the provided configuration and mutates the FlowContext.
func RunCompress(ctx *FlowContext, cfg CompressConfig, pool *ants.Pool) error {
	switch cfg.Format {
	case "zst":
		return compressMapperZST(ctx, cfg, pool)
	case "zip", "tar", "tar.zst":
		return compressReducer(ctx, cfg)
	default:
		return fmt.Errorf("unsupported format: %s", cfg.Format)
	}
}

// compressMapperZST implements the Mapper pattern for Zstandard, compressing each file individually using the worker pool.
func compressMapperZST(ctx *FlowContext, cfg CompressConfig, pool *ants.Pool) error {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error

	newFiles := make([]FileInfo, 0, len(ctx.Files))
	zstdLevel := getZstdLevel(cfg.Level)

	encPool := &sync.Pool{
		New: func() any {
			enc, _ := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstdLevel))
			return enc
		},
	}

	for _, item := range ctx.Files {
		if item.IsDir {
			continue
		}

		wg.Add(1)
		fileItem := item

		err := pool.Submit(func() {
			defer wg.Done()

			outPath := fileItem.Path + ".zst"
			err := compressSingleZST(fileItem.Path, outPath, encPool)

			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
					ctx.FailedFile = &fileItem
					ctx.LastError = err.Error()
				}
				mu.Unlock()
				return
			}

			stat, statErr := os.Stat(outPath)
			if statErr == nil {
				mu.Lock()
				newFiles = append(newFiles, FileInfo{
					Path:    outPath,
					Name:    stat.Name(),
					ModTime: stat.ModTime().Unix(),
					Size:    stat.Size(),
					IsDir:   false,
					RelDir:  fileItem.RelDir,
				})
				mu.Unlock()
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

	ctx.Files = newFiles
	return nil
}

// compressSingleZST streams a single file through a pooled Zstandard encoder to disk.
func compressSingleZST(inPath, outPath string, encPool *sync.Pool) error {
	inFile, err := os.Open(inPath)
	if err != nil {
		return err
	}
	defer inFile.Close()

	outFile, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	enc := encPool.Get().(*zstd.Encoder)
	enc.Reset(outFile)

	bufPtr := bufPool.Get().(*[]byte)
	_, copyErr := io.CopyBuffer(enc, inFile, *bufPtr)
	bufPool.Put(bufPtr)

	if closeErr := enc.Close(); closeErr != nil && copyErr == nil {
		copyErr = closeErr
	}
	encPool.Put(enc)

	return copyErr
}

// compressReducer acts as a Reducer, aggregating multiple files into a single archive file sequentially.
func compressReducer(ctx *FlowContext, cfg CompressConfig) error {
	if err := os.MkdirAll(filepath.Dir(cfg.Output), 0755); err != nil {
		return err
	}

	outFile, err := os.Create(cfg.Output)
	if err != nil {
		return err
	}
	defer outFile.Close()

	var archiveWriter io.Closer
	var zipW *zip.Writer
	var tarW *tar.Writer

	switch cfg.Format {
	case "zip":
		zipW = zip.NewWriter(outFile)
		zipLevel := getZipLevel(cfg.Level)
		zipW.RegisterCompressor(zip.Deflate, func(out io.Writer) (io.WriteCloser, error) {
			return flate.NewWriter(out, zipLevel)
		})
		archiveWriter = zipW
	case "tar":
		tarW = tar.NewWriter(outFile)
		archiveWriter = tarW
	case "tar.zst":
		zstdLevel := getZstdLevel(cfg.Level)
		zstEnc, err := zstd.NewWriter(outFile, zstd.WithEncoderLevel(zstdLevel))
		if err != nil {
			return err
		}
		tarW = tar.NewWriter(zstEnc)
		archiveWriter = &zstTarCloser{tarW: tarW, zstW: zstEnc}
	}

	var firstErr error
	var failedFile *FileInfo
	bufPtr := bufPool.Get().(*[]byte)

	for _, item := range ctx.Files {
		if item.IsDir {
			continue
		}

		file, err := os.Open(item.Path)
		if err != nil {
			firstErr = err
			failedFile = &item
			break
		}

		archivePath, err := getArchivePath(cfg.BaseDirs, item.Path)
		if err != nil {
			archivePath = filepath.Base(item.Path)
		}

		if zipW != nil {
			firstErr = writeZipEntry(zipW, item, archivePath, file, *bufPtr)
		} else if tarW != nil {
			firstErr = writeTarEntry(tarW, item, archivePath, file, *bufPtr)
		}

		file.Close()

		if firstErr != nil {
			failedFile = &item
			break
		}
	}

	bufPool.Put(bufPtr)

	if closeErr := archiveWriter.Close(); closeErr != nil && firstErr == nil {
		firstErr = closeErr
	}

	if firstErr != nil {
		ctx.FailedFile = failedFile
		ctx.LastError = firstErr.Error()
		return firstErr
	}

	stat, err := os.Stat(cfg.Output)
	if err != nil {
		return err
	}

	ctx.Files = []FileInfo{{
		Path:    cfg.Output,
		Name:    filepath.Base(cfg.Output),
		ModTime: stat.ModTime().Unix(),
		Size:    stat.Size(),
		IsDir:   false,
		RelDir:  "",
	}}

	return nil
}

// writeZipEntry creates a zip header and streams the file data safely using a shared buffer.
func writeZipEntry(w *zip.Writer, item FileInfo, archivePath string, src io.Reader, buf []byte) error {
	f, err := w.Create(archivePath)
	if err != nil {
		return err
	}
	_, err = io.CopyBuffer(f, src, buf)
	return err
}

// writeTarEntry creates a tar header and streams the file data safely using a shared buffer.
func writeTarEntry(w *tar.Writer, item FileInfo, archivePath string, src io.Reader, buf []byte) error {
	hdr := &tar.Header{
		Name:    archivePath,
		Mode:    0644,
		Size:    item.Size,
		ModTime: statModTime(item.ModTime),
	}
	if err := w.WriteHeader(hdr); err != nil {
		return err
	}
	_, err := io.CopyBuffer(w, src, buf)
	return err
}

// getZstdLevel translates a string representation or numeric level (1-9) into a Zstandard constant.
func getZstdLevel(level string) zstd.EncoderLevel {
	switch level {
	case "best":
		return zstd.SpeedBestCompression
	case "default":
		return zstd.SpeedDefault
	case "fast":
		return zstd.SpeedFastest
	}

	if val, err := strconv.Atoi(level); err == nil {
		switch {
		case val <= 3:
			return zstd.SpeedFastest
		case val <= 6:
			return zstd.SpeedDefault
		case val <= 8:
			return zstd.SpeedBetterCompression
		default:
			return zstd.SpeedBestCompression
		}
	}

	return zstd.SpeedFastest
}

// getZipLevel translates a string representation or numeric level (0-9) into a Flate constant.
func getZipLevel(level string) int {
	switch level {
	case "best":
		return flate.BestCompression
	case "default":
		return flate.DefaultCompression
	case "fast":
		return flate.BestSpeed
	}

	if val, err := strconv.Atoi(level); err == nil {
		if val >= 0 && val <= 9 {
			return val
		}
	}

	return flate.DefaultCompression
}

// zstTarCloser provides a combined closer for both the Tar writer and Zstandard encoder.
type zstTarCloser struct {
	tarW *tar.Writer
	zstW *zstd.Encoder
}

// Close gracefully closes the tar stream followed by the zstd encoder.
func (c *zstTarCloser) Close() error {
	if err := c.tarW.Close(); err != nil {
		c.zstW.Close()
		return err
	}
	return c.zstW.Close()
}

// getArchivePath calculates the correct relative path for an archive when multiple base directories are used.
func getArchivePath(baseDirs []string, currentFilePath string) (string, error) {
	absFilePath, err := filepath.Abs(currentFilePath)
	if err != nil {
		absFilePath = currentFilePath
	}

	var matchBase string
	var maxLen int

	for _, base := range baseDirs {
		absBase, err := filepath.Abs(base)
		if err != nil {
			continue
		}

		if (absFilePath == absBase || strings.HasPrefix(absFilePath, absBase+string(filepath.Separator))) && len(absBase) > maxLen {
			matchBase = absBase
			maxLen = len(absBase)
		}
	}

	var relPath string
	if matchBase != "" {
		parentDir := filepath.Dir(matchBase)
		relPath, err = filepath.Rel(parentDir, absFilePath)
		if err != nil {
			relPath = filepath.Base(currentFilePath)
		}
	} else {
		relPath, err = filepath.Rel(".", currentFilePath)
		if err != nil {
			relPath = filepath.Base(currentFilePath)
		}
	}

	archivePath := filepath.ToSlash(relPath)
	archivePath = strings.TrimPrefix(archivePath, "/")

	return archivePath, nil
}
