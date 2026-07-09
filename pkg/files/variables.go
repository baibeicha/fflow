package files

import (
	"sync"
)

// MergeContexts unifies files from multiple contexts and applies variable merging safely.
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
		MU:           new(sync.RWMutex),
	}

	for id, ctx := range contexts {
		MergeVariables(mergedCtx, ctx, id)
	}

	return mergedCtx
}

// MergeVariables safely merges exported variables from a source context into a target context.
func MergeVariables(target *FlowContext, source *FlowContext, sourceID string) {
	if source == nil || target == nil {
		return
	}

	source.MU.RLock()
	defer source.MU.RUnlock()
	target.MU.Lock()
	defer target.MU.Unlock()

	if sourceID == "main" {
		for key, val := range source.Vars {
			target.Vars[key] = val
		}
		return
	}

	for key := range source.ExportedKeys {
		val := source.Vars[key]

		namespaceKey := sourceID + "." + key
		target.Vars[namespaceKey] = val

		target.Vars[key] = val
		target.ExportedKeys[key] = struct{}{}
	}
}
