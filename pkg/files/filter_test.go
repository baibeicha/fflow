package files

import (
	"testing"
)

func TestFilterFiles(t *testing.T) {
	items := []FileInfo{
		{Name: "image1.JPG", Size: 100},
		{Name: "image2.jpg", Size: 200},
		{Name: "doc.pdf", Size: 300},
		{Name: "archive.ZIP", Size: 400},
	}

	filtered, stats, err := FilterFiles(items, map[string]string{"ext": "jpg"}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(filtered) != 2 {
		t.Fatalf("expected 2 files matching jpg (case-insensitive), got %d", len(filtered))
	}

	if stats.Files != 2 {
		t.Errorf("expected stats.Files == 2, got %d", stats.Files)
	}
	if stats.Bytes != 300 {
		t.Errorf("expected stats.Bytes == 300, got %d", stats.Bytes)
	}

	// Filter with dot prefix
	filtered, _, _ = FilterFiles(items, map[string]string{"ext": ".zip"}, nil)
	if len(filtered) != 1 || filtered[0].Name != "archive.ZIP" {
		t.Fatalf("expected 1 file archive.ZIP, got %v", filtered)
	}
}
