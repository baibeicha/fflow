package files

import (
	"path/filepath"
	"strings"
)

// FilterFiles filters a slice of FileInfo based on provided criteria in O(N).
func FilterFiles(items []FileInfo, args map[string]string, onProgress func()) ([]FileInfo, *TransferStats, error) {
	var filtered []FileInfo
	var stats TransferStats

	extFilter, hasExt := args["ext"]
	if hasExt && !strings.HasPrefix(extFilter, ".") {
		extFilter = "." + extFilter
	}

	for _, item := range items {
		keep := true

		if hasExt {
			if !strings.EqualFold(filepath.Ext(item.Name), extFilter) {
				keep = false
			}
		}

		if keep {
			filtered = append(filtered, item)
			stats.Files++
			stats.Bytes += item.Size
		}

		if onProgress != nil {
			onProgress()
		}
	}

	return filtered, &stats, nil
}
