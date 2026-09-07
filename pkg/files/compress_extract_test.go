package files

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/panjf2000/ants/v2"
)

func TestCompressAndExtract(t *testing.T) {
	pool, err := ants.NewPool(2)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Release()

	srcDir := t.TempDir()
	destDir := t.TempDir()

	f1 := filepath.Join(srcDir, "sample.txt")
	if err := os.WriteFile(f1, []byte("compress me please"), 0644); err != nil {
		t.Fatal(err)
	}

	zipOutput := filepath.Join(destDir, "test.zip")
	ctx := &FlowContext{
		Files: []FileInfo{
			{Path: f1, Name: "sample.txt", Size: 18, RelDir: ""},
		},
		Vars: make(map[string]string),
	}

	// 1. Compress into zip
	cfgCompress := CompressConfig{
		Format:   "zip",
		Output:   zipOutput,
		Level:    "default",
		BaseDirs: []string{srcDir},
	}
	err = RunCompress(ctx, cfgCompress, pool)
	if err != nil {
		t.Fatalf("RunCompress failed: %v", err)
	}

	if _, err := os.Stat(zipOutput); err != nil {
		t.Fatalf("zip file not created: %v", err)
	}

	// 2. Extract the zip
	extractDest := filepath.Join(destDir, "extracted")
	ctxExtract := &FlowContext{
		Files: []FileInfo{
			{Path: zipOutput, Name: "test.zip"},
		},
		Vars: make(map[string]string),
	}
	cfgExtract := ExtractConfig{
		Dest:     extractDest,
		Conflict: "overwrite",
	}
	err = RunExtract(ctxExtract, cfgExtract, pool)
	if err != nil {
		t.Fatalf("RunExtract failed: %v", err)
	}

	// Verify extracted content (archives preserve top-level base folder)
	extractedFile := filepath.Join(extractDest, filepath.Base(srcDir), "sample.txt")
	content, err := os.ReadFile(extractedFile)
	if err != nil {
		t.Fatalf("failed to read extracted file %s: %v", extractedFile, err)
	}
	if string(content) != "compress me please" {
		t.Fatalf("extracted content mismatch: %s", string(content))
	}
}
