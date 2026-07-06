package files

// mergeFiles deduplicates and merges multiple FileInfo slices in O(N) time complexity.
func mergeFiles(fileSlices ...[]FileInfo) []FileInfo {
	var totalCapacity int
	for _, slice := range fileSlices {
		totalCapacity += len(slice)
	}

	merged := make([]FileInfo, 0, totalCapacity)
	seen := make(map[string]struct{}, totalCapacity)

	for _, slice := range fileSlices {
		for _, file := range slice {
			if _, exists := seen[file.Path]; !exists {
				seen[file.Path] = struct{}{}
				merged = append(merged, file)
			}
		}
	}

	return merged
}
