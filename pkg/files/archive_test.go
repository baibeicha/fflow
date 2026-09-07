package files

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestCreateZip(t *testing.T) {
	tempDir := t.TempDir()
	f1 := filepath.Join(tempDir, "file1.txt")
	f2 := filepath.Join(tempDir, "sub", "file2.txt")

	if err := os.MkdirAll(filepath.Dir(f2), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f1, []byte("content1"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte("content2"), 0644); err != nil {
		t.Fatal(err)
	}

	items := []FileInfo{
		{Path: f1, Name: "file1.txt", Size: 8, RelDir: ""},
		{Path: f2, Name: "file2.txt", Size: 8, RelDir: "sub"},
	}

	zipPath := filepath.Join(tempDir, "output.zip")
	res, stats, err := CreateZip(items, zipPath, nil)
	if err != nil {
		t.Fatalf("CreateZip failed: %v", err)
	}

	if len(res) != 2 || stats.Files != 2 || stats.Bytes != 16 {
		t.Fatalf("unexpected stats: files=%d, bytes=%d", stats.Files, stats.Bytes)
	}

	// Verify zip contents and paths
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatalf("failed to open created zip: %v", err)
	}
	defer r.Close()

	if len(r.File) != 2 {
		t.Fatalf("expected 2 files in zip, found %d", len(r.File))
	}

	foundPaths := make(map[string]string)
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		foundPaths[f.Name] = string(data)
	}

	// Ensure paths are relative (not absolute Windows drive paths!)
	if foundPaths["file1.txt"] != "content1" {
		t.Errorf("expected file1.txt content1, got %v", foundPaths["file1.txt"])
	}
	if foundPaths["sub/file2.txt"] != "content2" {
		t.Errorf("expected sub/file2.txt content2, got %v", foundPaths["sub/file2.txt"])
	}
}
