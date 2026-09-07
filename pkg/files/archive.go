package files

import (
	"archive/zip"
	"bufio"
	"io"
	"os"
	"path/filepath"
)

// CreateZip creates a zip archive. Context remains unchanged.
func CreateZip(items []FileInfo, destZip string, onProgress func()) ([]FileInfo, *TransferStats, error) {
	var stats TransferStats

	if err := os.MkdirAll(filepath.Dir(destZip), 0755); err != nil {
		return nil, nil, err
	}

	outFile, err := os.Create(destZip)
	if err != nil {
		return nil, nil, err
	}
	defer outFile.Close()

	bufWriter := bufio.NewWriterSize(outFile, 256*1024)
	w := zip.NewWriter(bufWriter)

	for _, item := range items {
		if item.IsDir {
			if onProgress != nil {
				onProgress()
			}
			continue
		}

		file, err := os.Open(item.Path)
		if err != nil {
			return nil, nil, err
		}

		var zipPath string
		if item.RelDir != "" && item.RelDir != "." {
			zipPath = filepath.ToSlash(filepath.Join(item.RelDir, item.Name))
		} else {
			zipPath = item.Name
		}

		fi, err := file.Stat()
		if err != nil {
			file.Close()
			return nil, nil, err
		}

		header, err := zip.FileInfoHeader(fi)
		if err != nil {
			file.Close()
			return nil, nil, err
		}
		header.Name = zipPath
		header.Method = zip.Deflate

		f, err := w.CreateHeader(header)
		if err != nil {
			file.Close()
			return nil, nil, err
		}

		if _, err = io.Copy(f, file); err != nil {
			file.Close()
			return nil, nil, err
		}
		file.Close()

		stats.Files++
		stats.Bytes += item.Size
		if onProgress != nil {
			onProgress()
		}
	}

	if err := w.Close(); err != nil {
		return nil, nil, err
	}
	if err := bufWriter.Flush(); err != nil {
		return nil, nil, err
	}

	return items, &stats, nil
}
