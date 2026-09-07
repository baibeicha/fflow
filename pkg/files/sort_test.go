package files

import (
	"testing"
	"time"
)

func TestBuildSorter(t *testing.T) {
	items := []FileInfo{
		{Name: "c.txt", Size: 100, ModTime: 1000},
		{Name: "a.txt", Size: 300, ModTime: 3000},
		{Name: "b.txt", Size: 200, ModTime: 2000},
	}

	// 1. Sort by size descending
	sorter := BuildSorter([]string{"size:desc"})
	sorter.SortFiles(items)

	if items[0].Name != "a.txt" || items[1].Name != "b.txt" || items[2].Name != "c.txt" {
		t.Fatalf("expected [a, b, c] by size:desc, got [%s, %s, %s]", items[0].Name, items[1].Name, items[2].Name)
	}

	// 2. Sort by name ascending
	sorter = BuildSorter([]string{"name:asc"})
	sorter.SortFiles(items)

	if items[0].Name != "a.txt" || items[1].Name != "b.txt" || items[2].Name != "c.txt" {
		t.Fatalf("expected [a, b, c] by name:asc, got [%s, %s, %s]", items[0].Name, items[1].Name, items[2].Name)
	}

	// 3. Sort by modtime descending
	sorter = BuildSorter([]string{"modtime:desc"})
	sorter.SortFiles(items)

	if items[0].Name != "a.txt" || items[1].Name != "b.txt" || items[2].Name != "c.txt" {
		t.Fatalf("expected [a, b, c] by modtime:desc, got [%s, %s, %s]", items[0].Name, items[1].Name, items[2].Name)
	}
}

func TestSortCaseInsensitiveUTF8(t *testing.T) {
	items := []FileInfo{
		{Name: "яблоко.txt"},
		{Name: "Арбуз.txt"},
		{Name: "банан.txt"},
		{Name: "БОБ.txt"},
	}

	sorter := BuildSorter([]string{"name:asc"})
	sorter.SortFiles(items)

	expected := []string{"Арбуз.txt", "банан.txt", "БОБ.txt", "яблоко.txt"}
	for i, exp := range expected {
		if items[i].Name != exp {
			t.Errorf("at index %d: expected %s, got %s", i, exp, items[i].Name)
		}
	}
}

func TestMultiCriteriaSort(t *testing.T) {
	now := time.Now().Unix()
	items := []FileInfo{
		{Name: "b.txt", Size: 100, ModTime: now},
		{Name: "a.txt", Size: 200, ModTime: now},
		{Name: "c.txt", Size: 100, ModTime: now},
	}

	// First by size descending (a:200 first), then by name ascending (b:100 then c:100)
	sorter := BuildSorter([]string{"size:desc", "name:asc"})
	sorter.SortFiles(items)

	if items[0].Name != "a.txt" {
		t.Errorf("expected a.txt first, got %s", items[0].Name)
	}
	if items[1].Name != "b.txt" {
		t.Errorf("expected b.txt second, got %s", items[1].Name)
	}
	if items[2].Name != "c.txt" {
		t.Errorf("expected c.txt third, got %s", items[2].Name)
	}
}
