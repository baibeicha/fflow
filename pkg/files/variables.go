package files

// MergeContexts unifies files from multiple contexts and applies variable merging.
func MergeContexts(contexts map[string]*FlowContext) *FlowContext {
	if len(contexts) == 0 {
		return &FlowContext{}
	}

	var allFiles [][]FileInfo
	for _, ctx := range contexts {
		allFiles = append(allFiles, ctx.Files)
	}

	mergedCtx := &FlowContext{
		Files:        mergeFiles(allFiles...),
		Vars:         make(map[string]string),
		ExportedKeys: make(map[string]struct{}),
		Stats:        TransferStats{},
	}

	for id, ctx := range contexts {
		MergeVariables(mergedCtx, ctx, id)
	}

	return mergedCtx
}

// MergeVariables merges exported variables from a source context into a target context.
func MergeVariables(target *FlowContext, source *FlowContext, sourceID string) {
	for key := range source.ExportedKeys {
		val := source.Vars[key]

		namespaceKey := sourceID + "." + key
		target.Vars[namespaceKey] = val

		target.Vars[key] = val
	}
}
