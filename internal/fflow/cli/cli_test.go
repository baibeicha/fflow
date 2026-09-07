package cli

import (
	"testing"
)

func TestParseSize(t *testing.T) {
	tests := []struct {
		input       string
		expectedVal int64
	}{
		{"100", 100},
		{"1024b", 1024},
		{"1kb", 1024},
		{"1.5kb", 1536},
		{"2mb", 2 * 1024 * 1024},
		{"1.5mb", int64(1.5 * 1024 * 1024)},
		{"1gb", 1024 * 1024 * 1024},
		{"0.5gb", int64(0.5 * 1024 * 1024 * 1024)},
	}

	for _, tc := range tests {
		val, _ := parseSize(tc.input)
		if val != tc.expectedVal {
			t.Errorf("for %s: expected %d, got %d", tc.input, tc.expectedVal, val)
		}
	}
}

func TestSplitArgs(t *testing.T) {
	cmd := `fflow --exec "echo hello world" -d 'my folder/path' -w`
	parts := splitArgs(cmd)

	expected := []string{
		"fflow",
		"--exec",
		"echo hello world",
		"-d",
		"my folder/path",
		"-w",
	}

	if len(parts) != len(expected) {
		t.Fatalf("expected %d parts, got %d: %v", len(expected), len(parts), parts)
	}

	for i, exp := range expected {
		if parts[i] != exp {
			t.Errorf("at index %d: expected '%s', got '%s'", i, exp, parts[i])
		}
	}
}
