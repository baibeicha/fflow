package files

import (
	"archive/tar"
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/klauspost/compress/zip"
	"github.com/klauspost/compress/zstd"
	"github.com/panjf2000/ants/v2"
)

var zstdDecoderPool = sync.Pool{
	New: func() any {
		dec, _ := zstd.NewReader(nil)
		return dec
	},
}

var bufioReaderPool = sync.Pool{
	New: func() any {
		return bufio.NewReaderSize(nil, 64*1024)
	},
}

// RunExtract executes the extraction step, replacing the original archive with its contents in the context.
func RunExtract(ctx *FlowContext, cfg ExtractConfig, pool *ants.Pool) error {
	if err := os.MkdirAll(cfg.Dest, 0755); err != nil {
		return err
	}

	rootArchives := make([]FileInfo, len(ctx.Files))
	copy(rootArchives, ctx.Files)

	currentArchives := make([]FileInfo, len(ctx.Files))
	copy(currentArchives, ctx.Files)

	extractCtx := &ExtractContext{
		FinalFiles:    make([]FileInfo, 0, len(ctx.Files)*2),
		Intermediates: make(map[string]struct{}),
	}

	for len(currentArchives) > 0 {
		var nextArchives []FileInfo
		var wg sync.WaitGroup

		for _, arch := range currentArchives {
			wg.Add(1)
			archItem := arch

			err := pool.Submit(func() {
				defer wg.Done()
				extractSingleArchive(archItem, cfg, extractCtx, &nextArchives, pool)
			})

			if err != nil {
				wg.Done()
				extractCtx.handleError(FileInfo{Path: arch.Path}, err)
				break
			}
		}

		wg.Wait()

		if extractCtx.FirstErr != nil {
			ctx.FailedFile = extractCtx.FailedFile
			ctx.LastError = extractCtx.FirstErr.Error()
			return extractCtx.FirstErr
		}

		for _, arch := range currentArchives {
			if _, ok := extractCtx.Intermediates[arch.Path]; ok {
				os.Remove(arch.Path)
			}
		}

		currentArchives = nextArchives
	}

	if cfg.DeleteSource {
		for _, arch := range rootArchives {
			os.Remove(arch.Path)
		}
	}

	ctx.Files = extractCtx.FinalFiles
	return nil
}

// extractSingleArchive routes the archive to the appropriate extraction algorithm based on its extension.
func extractSingleArchive(arch FileInfo, cfg ExtractConfig, extCtx *ExtractContext, nextArchives *[]FileInfo, pool *ants.Pool) {
	ext := strings.ToLower(filepath.Ext(arch.Name))

	if strings.HasSuffix(strings.ToLower(arch.Name), ".tar.zst") {
		extCtx.handleError(arch, extractTarStream(arch.Path, cfg, extCtx, nextArchives, true))
		return
	}

	switch ext {
	case ".zip":
		extCtx.handleError(arch, extractZip(arch.Path, cfg, extCtx, nextArchives, pool))
	case ".tar":
		extCtx.handleError(arch, extractTarStream(arch.Path, cfg, extCtx, nextArchives, false))
	case ".zst":
		extCtx.handleError(arch, extractZstSingle(arch.Path, cfg, extCtx, nextArchives))
	default:
		extCtx.addFinalFile(arch)
	}
}

// extractZip processes a ZIP archive, distributing individual file extraction tasks to the worker pool safely.
func extractZip(archPath string, cfg ExtractConfig, extCtx *ExtractContext, nextArchives *[]FileInfo, pool *ants.Pool) error {
	r, err := zip.OpenReader(archPath)
	if err != nil {
		return err
	}
	defer r.Close()

	var wg sync.WaitGroup
	var submitErr error

	for _, f := range r.File {
		if extCtx.FirstErr != nil {
			break
		}

		wg.Add(1)
		zipFile := f

		err := pool.Submit(func() {
			defer wg.Done()

			rc, err := zipFile.Open()
			if err != nil {
				extCtx.handleError(FileInfo{Path: zipFile.Name}, err)
				return
			}
			defer rc.Close()

			processExtractedFile(zipFile.Name, zipFile.FileInfo().IsDir(), rc, cfg, extCtx, nextArchives)
		})

		if err != nil {
			wg.Done()
			submitErr = err
			break
		}
	}

	wg.Wait()
	return submitErr
}

// extractTarStream reads a TAR (or TAR.ZST) stream sequentially and writes to disk directly using a shared buffer pool.
func extractTarStream(archPath string, cfg ExtractConfig, extCtx *ExtractContext, nextArchives *[]FileInfo, isZst bool) error {
	f, err := os.Open(archPath)
	if err != nil {
		return err
	}
	defer f.Close()

	buf := bufioReaderPool.Get().(*bufio.Reader)
	buf.Reset(f)
	defer func() {
		buf.Reset(nil)
		bufioReaderPool.Put(buf)
	}()

	var tr *tar.Reader
	var dec *zstd.Decoder

	if isZst {
		dec = zstdDecoderPool.Get().(*zstd.Decoder)
		dec.Reset(buf)
		defer zstdDecoderPool.Put(dec)
		tr = tar.NewReader(dec)
	} else {
		tr = tar.NewReader(buf)
	}

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		if extCtx.FirstErr != nil {
			break
		}

		processExtractedFile(hdr.Name, hdr.FileInfo().IsDir(), tr, cfg, extCtx, nextArchives)
	}

	return nil
}

// extractZstSingle decompresses a raw Zstandard compressed file sequentially using the decoder pool.
func extractZstSingle(archPath string, cfg ExtractConfig, extCtx *ExtractContext, nextArchives *[]FileInfo) error {
	f, err := os.Open(archPath)
	if err != nil {
		return err
	}
	defer f.Close()

	dec := zstdDecoderPool.Get().(*zstd.Decoder)
	dec.Reset(f)
	defer zstdDecoderPool.Put(dec)

	originalName := strings.TrimSuffix(filepath.Base(archPath), ".zst")
	processExtractedFile(originalName, false, dec, cfg, extCtx, nextArchives)
	return nil
}

// processExtractedFile applies Zip Slip and Symlink protection, resolves name conflicts, and safely streams the reader to disk.
func processExtractedFile(rawPath string, isDir bool, src io.Reader, cfg ExtractConfig, extCtx *ExtractContext, nextArchives *[]FileInfo) {
	safePath, err := sanitizeArchivePath(cfg.Dest, rawPath)
	if err != nil {
		extCtx.handleError(FileInfo{Path: rawPath}, err)
		return
	}

	if isDir {
		os.MkdirAll(safePath, 0755)
		return
	}

	os.MkdirAll(filepath.Dir(safePath), 0755)

	finalPath, skip, err := resolveConflict(safePath, cfg.Conflict)
	if err != nil {
		extCtx.handleError(FileInfo{Path: safePath}, err)
		return
	}
	if skip {
		return
	}

	fi, statErr := os.Lstat(finalPath)
	if statErr == nil && fi.Mode()&os.ModeSymlink != 0 {
		extCtx.handleError(FileInfo{Path: finalPath}, fmt.Errorf("symlink overwriting is strictly forbidden: %s", finalPath))
		return
	}

	outFile, err := os.OpenFile(finalPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		extCtx.handleError(FileInfo{Path: finalPath}, err)
		return
	}

	bufPtr := bufPool.Get().(*[]byte)
	_, copyErr := io.CopyBuffer(outFile, src, *bufPtr)
	bufPool.Put(bufPtr)
	outFile.Close()

	if copyErr != nil {
		extCtx.handleError(FileInfo{Path: finalPath}, copyErr)
		return
	}

	stat, err := os.Stat(finalPath)
	if err != nil {
		extCtx.handleError(FileInfo{Path: finalPath}, err)
		return
	}

	newFI := FileInfo{
		Path:    finalPath,
		Name:    stat.Name(),
		ModTime: stat.ModTime().Unix(),
		Size:    stat.Size(),
		IsDir:   false,
		RelDir:  "",
	}

	extCtx.Mu.Lock()
	defer extCtx.Mu.Unlock()

	if cfg.Recursive && isArchiveExt(finalPath) {
		*nextArchives = append(*nextArchives, newFI)
		extCtx.Intermediates[finalPath] = struct{}{}
	} else {
		extCtx.FinalFiles = append(extCtx.FinalFiles, newFI)
	}
}

// sanitizeArchivePath protects against Zip Slip attacks by ensuring the calculated path is within the target directory.
func sanitizeArchivePath(dest, filePath string) (string, error) {
	vol := filepath.VolumeName(filePath)
	if vol != "" {
		filePath = filePath[len(vol):]
	}
	filePath = strings.TrimLeft(filePath, `/\`)

	targetPath := filepath.Join(dest, filePath)

	absDest, err := filepath.Abs(dest)
	if err != nil {
		return "", err
	}

	absTarget, err := filepath.Abs(targetPath)
	if err != nil {
		return "", err
	}

	rel, err := filepath.Rel(absDest, absTarget)
	if err != nil || strings.HasPrefix(rel, "..") || rel == ".." {
		return "", fmt.Errorf("illegal file path (Zip Slip): %s", filePath)
	}

	return targetPath, nil
}

// resolveConflict determines the final path based on the user's conflict resolution strategy.
func resolveConflict(targetPath, conflictStrategy string) (string, bool, error) {
	_, err := os.Stat(targetPath)
	if os.IsNotExist(err) {
		return targetPath, false, nil
	}

	switch conflictStrategy {
	case "overwrite":
		os.Remove(targetPath)
		return targetPath, false, nil
	case "skip":
		return "", true, nil
	case "rename":
		return generateUniqueName(targetPath)
	default:
		return targetPath, false, nil
	}
}

// generateUniqueName iteratively modifies the filename until a non-existent path is found.
func generateUniqueName(originalPath string) (string, bool, error) {
	ext := filepath.Ext(originalPath)
	base := strings.TrimSuffix(originalPath, ext)

	for i := 1; i < 10000; i++ {
		newPath := fmt.Sprintf("%s (%d)%s", base, i, ext)
		_, err := os.Stat(newPath)
		if os.IsNotExist(err) {
			return newPath, false, nil
		}
	}
	return "", false, errors.New("could not generate unique filename")
}

// handleError safely records the first encountered error across parallel worker threads.
func (ec *ExtractContext) handleError(file FileInfo, err error) {
	if err == nil {
		return
	}
	ec.Mu.Lock()
	defer ec.Mu.Unlock()
	if ec.FirstErr == nil {
		ec.FirstErr = err
		ec.FailedFile = &file
	}
}

// addFinalFile safely appends a processed file to the final context tracking slice.
func (ec *ExtractContext) addFinalFile(file FileInfo) {
	ec.Mu.Lock()
	defer ec.Mu.Unlock()
	ec.FinalFiles = append(ec.FinalFiles, file)
}

// isArchiveExt helper identifies file types supported for recursive extraction.
func isArchiveExt(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	if strings.HasSuffix(strings.ToLower(path), ".tar.zst") {
		return true
	}
	return ext == ".zip" || ext == ".tar" || ext == ".zst"
}

// statModTime safely extracts the Unix timestamp into a time.Time structure for Tar headers.
func statModTime(modTime int64) time.Time {
	return time.Unix(modTime, 0)
}
