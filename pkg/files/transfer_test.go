package files

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/panjf2000/ants/v2"
)

func TestGetUniqueDestPath(t *testing.T) {
	tempDir := t.TempDir()

	// Initial file doesn't exist
	p1 := getUniqueDestPath(tempDir, "file.txt", "", false)
	expectedP1 := filepath.Join(tempDir, "file.txt")
	if p1 != expectedP1 {
		t.Errorf("expected %s, got %s", expectedP1, p1)
	}

	// Create file.txt
	if err := os.WriteFile(expectedP1, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	// Now with empty suffix, next name should be "file (1).txt" without double space
	p2 := getUniqueDestPath(tempDir, "file.txt", "", false)
	expectedP2 := filepath.Join(tempDir, "file (1).txt")
	if p2 != expectedP2 {
		t.Errorf("expected %s, got %s", expectedP2, p2)
	}

	// Now with suffix "copy"
	pCopy := getUniqueDestPath(tempDir, "file.txt", "copy", false)
	expectedPCopy := filepath.Join(tempDir, "file copy.txt")
	if pCopy != expectedPCopy {
		t.Errorf("expected %s, got %s", expectedPCopy, pCopy)
	}
}

func TestTransferFilesCopyAndMove(t *testing.T) {
	pool, err := ants.NewPool(2)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Release()

	srcDir := t.TempDir()
	dstDir := t.TempDir()

	f1 := filepath.Join(srcDir, "doc.txt")
	if err := os.WriteFile(f1, []byte("hello copy"), 0644); err != nil {
		t.Fatal(err)
	}

	items := []FileInfo{
		{Path: f1, Name: "doc.txt", Size: 10, RelDir: ""},
	}

	// 1. Copy file
	newFiles, stats, err := TransferFiles(items, []string{dstDir}, false, false, "", pool, nil)
	if err != nil {
		t.Fatalf("TransferFiles copy failed: %v", err)
	}
	if len(newFiles) != 1 || stats.Files != 1 || stats.Bytes != 10 {
		t.Fatalf("unexpected copy stats: files=%d, bytes=%d", stats.Files, stats.Bytes)
	}

	copiedPath := filepath.Join(dstDir, "doc.txt")
	content, err := os.ReadFile(copiedPath)
	if err != nil || string(content) != "hello copy" {
		t.Fatalf("copied file content mismatch: %v", err)
	}

	// Original should still exist
	if _, err := os.Stat(f1); err != nil {
		t.Fatalf("original file missing after copy: %v", err)
	}

	// 2. Move file
	dstDir2 := t.TempDir()
	_, statsMove, err := TransferFiles(items, []string{dstDir2}, true, false, "", pool, nil)
	if err != nil {
		t.Fatalf("TransferFiles move failed: %v", err)
	}
	if statsMove.Files != 1 {
		t.Fatalf("expected 1 file moved, got %d", statsMove.Files)
	}

	// Original should NOT exist after move
	if _, err := os.Stat(f1); !os.IsNotExist(err) {
		t.Fatalf("original file still exists after move")
	}

	// Moved file should exist in dstDir2
	movedPath := filepath.Join(dstDir2, "doc.txt")
	if _, err := os.Stat(movedPath); err != nil {
		t.Fatalf("moved file does not exist: %v", err)
	}
}
