package files

import (
	"strings"
	"testing"

	"github.com/panjf2000/ants/v2"
)

func TestDAGValidation(t *testing.T) {
	// 1. Unknown dependency
	nodesMissing := []PipelineNode{
		{ID: "node1", Steps: nil},
		{ID: "node2", DependsOn: []string{"node_unknown"}},
	}
	dmMissing := NewDAGManager(nodesMissing)
	if err := dmMissing.Validate(); err == nil || !strings.Contains(err.Error(), "unknown node") {
		t.Fatalf("expected unknown node error, got %v", err)
	}

	// 2. Cyclic dependency: node1 -> node2 -> node1
	nodesCycle := []PipelineNode{
		{ID: "node1", DependsOn: []string{"node2"}},
		{ID: "node2", DependsOn: []string{"node1"}},
	}
	dmCycle := NewDAGManager(nodesCycle)
	if err := dmCycle.Validate(); err == nil || !strings.Contains(err.Error(), "cycle detected") {
		t.Fatalf("expected cycle detected error, got %v", err)
	}

	// 3. Valid DAG
	nodesValid := []PipelineNode{
		{ID: "root"},
		{ID: "child1", DependsOn: []string{"root"}},
		{ID: "child2", DependsOn: []string{"root"}},
		{ID: "merge", DependsOn: []string{"child1", "child2"}},
	}
	dmValid := NewDAGManager(nodesValid)
	if err := dmValid.Validate(); err != nil {
		t.Fatalf("expected valid DAG, got error: %v", err)
	}
}

func TestDAGExecutionDependencies(t *testing.T) {
	pool, err := ants.NewPool(4)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Release()

	// Initial context has 3 files
	initialCtx := &FlowContext{
		Files: []FileInfo{
			{Name: "file1.txt", Size: 10},
			{Name: "file2.jpg", Size: 20},
			{Name: "file3.png", Size: 30},
		},
		Vars: make(map[string]string),
	}

	// Node A filters by .jpg -> only file2.jpg
	// Node B depends on Node A. It should only see file2.jpg (NOT all 3 files resurrected!)
	nodes := []PipelineNode{
		{
			ID: "filter_jpg",
			Steps: []PipelineStep{
				{
					Action: "filter",
					Args:   map[string]string{"ext": "jpg"},
				},
			},
		},
		{
			ID: "check_dep",
			DependsOn: []string{"filter_jpg"},
			Steps: []PipelineStep{
				{
					Action: "var",
					Args:   map[string]string{"name": "stage", "value": "2"},
				},
			},
		},
	}

	dm := NewDAGManager(nodes)
	err = dm.Execute(initialCtx, pool, nil)
	if err != nil {
		t.Fatalf("DAG execution failed: %v", err)
	}

	resA := dm.results["filter_jpg"]
	if resA == nil || len(resA.Context.Files) != 1 || resA.Context.Files[0].Name != "file2.jpg" {
		t.Fatalf("node filter_jpg expected 1 file (file2.jpg), got %v", resA)
	}

	resB := dm.results["check_dep"]
	if resB == nil || len(resB.Context.Files) != 1 || resB.Context.Files[0].Name != "file2.jpg" {
		t.Fatalf("node check_dep expected 1 file from dependency (file2.jpg), got %v", resB)
	}
}
