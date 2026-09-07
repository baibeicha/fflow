package files

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/panjf2000/ants/v2"
)

// DAGNodeResult holds the final context and error state of a completed pipeline node.
type DAGNodeResult struct {
	Context *FlowContext
	Error   error
}

// ExecutionError encapsulates the error and the file that caused it during pipeline execution.
type ExecutionError struct {
	Err        error
	FailedFile *FileInfo
	NodeID     string
}

// FileError wraps a standard error with the associated file information to pinpoint failures.
type FileError struct {
	Err  error
	File FileInfo
}

// Error returns the formatted error string natively.
func (e *FileError) Error() string {
	return fmt.Sprintf("file %s: %v", e.File.Name, e.Err)
}

// Unwrap safely returns the underlying error for standard library compatibility.
func (e *FileError) Unwrap() error {
	return e.Err
}

// DAGManager orchestrates the concurrent execution of pipeline nodes respecting their dependencies.
type DAGManager struct {
	nodes      map[string]PipelineNode
	signals    map[string]chan struct{}
	results    map[string]*DAGNodeResult
	resultsMu  sync.RWMutex
	globalErr  *ExecutionError
	errMu      sync.RWMutex
	ctx        context.Context
	cancelFunc context.CancelFunc
}

// NewDAGManager constructs a new DAGManager for the provided pipeline nodes.
func NewDAGManager(nodes []PipelineNode) *DAGManager {
	ctx, cancel := context.WithCancel(context.Background())
	dm := &DAGManager{
		nodes:      make(map[string]PipelineNode),
		signals:    make(map[string]chan struct{}),
		results:    make(map[string]*DAGNodeResult),
		ctx:        ctx,
		cancelFunc: cancel,
	}

	for _, node := range nodes {
		dm.nodes[node.ID] = node
		dm.signals[node.ID] = make(chan struct{})
	}

	return dm
}

// SetGlobalError safely registers the first encountered error across all concurrently executing nodes.
func (dm *DAGManager) SetGlobalError(err error, file *FileInfo, nodeID string) {
	dm.errMu.Lock()
	defer dm.errMu.Unlock()
	if dm.globalErr == nil {
		dm.globalErr = &ExecutionError{
			Err:        err,
			FailedFile: file,
			NodeID:     nodeID,
		}
		dm.cancelFunc()
	}
}

// GetGlobalError retrieves the globally registered execution error, if any exists.
func (dm *DAGManager) GetGlobalError() *ExecutionError {
	dm.errMu.RLock()
	defer dm.errMu.RUnlock()
	return dm.globalErr
}

// Validate checks for unknown dependencies and cyclic references in the DAG.
func (dm *DAGManager) Validate() error {
	for id, node := range dm.nodes {
		for _, dep := range node.DependsOn {
			if _, exists := dm.nodes[dep]; !exists {
				return fmt.Errorf("node '%s' depends on unknown node '%s'", id, dep)
			}
		}
	}

	visited := make(map[string]int) // 0: unvisited, 1: visiting, 2: visited
	var hasCycle func(string) bool
	hasCycle = func(id string) bool {
		visited[id] = 1
		for _, dep := range dm.nodes[id].DependsOn {
			if visited[dep] == 1 {
				return true
			}
			if visited[dep] == 0 {
				if hasCycle(dep) {
					return true
				}
			}
		}
		visited[id] = 2
		return false
	}

	for id := range dm.nodes {
		if visited[id] == 0 {
			if hasCycle(id) {
				return fmt.Errorf("cycle detected in pipeline DAG involving node '%s'", id)
			}
		}
	}

	return nil
}

// Execute orchestrates the scheduling and execution of the entire DAG using a shared pool.
func (dm *DAGManager) Execute(initialCtx *FlowContext, pool *ants.Pool, onProgress func(action string, current, total int)) error {
	defer dm.cancelFunc()

	if err := dm.Validate(); err != nil {
		return err
	}

	var wg sync.WaitGroup

	for _, node := range dm.nodes {
		wg.Add(1)
		go func(n PipelineNode) {
			defer func() {
				if r := recover(); r != nil {
					dm.SetGlobalError(fmt.Errorf("panic in node '%s': %v", n.ID, r), nil, n.ID)
				}
			}()
			dm.runNode(n, initialCtx, pool, &wg, onProgress)
		}(node)
	}

	wg.Wait()

	if gErr := dm.GetGlobalError(); gErr != nil {
		return fmt.Errorf("pipeline failed at node '%s': %w", gErr.NodeID, gErr.Err)
	}

	return nil
}

// runNode waits for dependencies, evaluates execution conditions, and processes the node's steps.
func (dm *DAGManager) runNode(node PipelineNode, initialCtx *FlowContext, pool *ants.Pool, wg *sync.WaitGroup, onProgress func(action string, current, total int)) {
	defer wg.Done()
	defer close(dm.signals[node.ID])

	depHasError := false
	depContexts := make(map[string]*FlowContext)

	for _, depID := range node.DependsOn {
		sig, ok := dm.signals[depID]
		if !ok {
			depHasError = true
			continue
		}
		<-sig

		dm.resultsMu.RLock()
		res := dm.results[depID]
		dm.resultsMu.RUnlock()

		if res != nil {
			if res.Error != nil {
				depHasError = true
			}
			if res.Context != nil {
				depContexts[depID] = res.Context
			}
		}
	}

	var currentCtx *FlowContext
	if len(node.DependsOn) == 0 {
		currentCtx = initialCtx.SpawnChild()
	} else if len(depContexts) == 1 {
		for _, ctx := range depContexts {
			currentCtx = ctx.SpawnChild()
		}
	} else if len(depContexts) > 1 {
		currentCtx = MergeContexts(depContexts)
	} else {
		currentCtx = initialCtx.SpawnChild()
	}

	shouldRun := false
	switch node.RunCondition {
	case "always":
		shouldRun = true
	case "on_error":
		if depHasError || dm.GetGlobalError() != nil {
			shouldRun = true
		}
	case "success", "":
		if !depHasError && dm.GetGlobalError() == nil {
			shouldRun = true
		}
	}

	if !shouldRun {
		dm.resultsMu.Lock()
		dm.results[node.ID] = &DAGNodeResult{
			Context: currentCtx,
			Error:   nil,
		}
		dm.resultsMu.Unlock()
		return
	}

	if node.RunCondition == "on_error" {
		if gErr := dm.GetGlobalError(); gErr != nil {
			currentCtx.LastError = gErr.Err.Error()
			currentCtx.FailedFile = gErr.FailedFile
		}
	}

	err := ExecuteSteps(dm.ctx, currentCtx, node.Steps, pool, onProgress)
	if err != nil {
		var failedFile *FileInfo
		if fileErr, ok := errors.AsType[*FileError](err); ok {
			failedFile = &fileErr.File
		}
		dm.SetGlobalError(err, failedFile, node.ID)
	}

	dm.resultsMu.Lock()
	dm.results[node.ID] = &DAGNodeResult{
		Context: currentCtx,
		Error:   err,
	}
	dm.resultsMu.Unlock()
}
