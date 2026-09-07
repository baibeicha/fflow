package files

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFolderWalkExtensionsAndSize(t *testing.T) {
	tempDir := t.TempDir()

	// Create test files
	f1 := filepath.Join(tempDir, "test1.TXT")
	f2 := filepath.Join(tempDir, "test2.txt")
	f3 := filepath.Join(tempDir, "test3.go")
	f4 := filepath.Join(tempDir, "large.txt")

	if err := os.WriteFile(f1, []byte("short"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte("short2"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f3, []byte("package main"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f4, []byte("this is a much larger file content for testing size limits"), 0644); err != nil {
		t.Fatal(err)
	}

	// 1. Search with case-insensitive extension
	fsc := NewFolderSearchConfig(true, tempDir)
	fsc.SearchForExtensions("txt")

	files, err := CollectFiles(fsc)
	if err != nil {
		t.Fatalf("CollectFiles error: %v", err)
	}

	// Expect test1.TXT, test2.txt, large.txt
	if len(files) != 3 {
		t.Fatalf("expected 3 txt files (including uppercase TXT), got %d: %v", len(files), files)
	}

	// 2. Search with size filter: max 10 bytes
	fscMax := NewFolderSearchConfig(true, tempDir)
	fscMax.SearchForExtensions("txt")
	fscMax.SetMaxSize(10)

	filesMax, err := CollectFiles(fscMax)
	if err != nil {
		t.Fatalf("CollectFiles error: %v", err)
	}
	// large.txt is > 10 bytes, so only test1 and test2 should remain
	if len(filesMax) != 2 {
		t.Fatalf("expected 2 files with size <= 10, got %d: %v", len(filesMax), filesMax)
	}

	// 3. Blacklist
	fscBlack := NewFolderSearchConfig(true, tempDir)
	fscBlack.SearchForExtensions("txt")
	fscBlack.AddToBlackList("test1.TXT")

	filesBlack, err := CollectFiles(fscBlack)
	if err != nil {
		t.Fatalf("CollectFiles error: %v", err)
	}
	for _, f := range filesBlack {
		if f.Name == "test1.TXT" {
			t.Errorf("expected test1.TXT to be blacklisted, but found in results")
		}
	}
}
