package countingwriter

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestCountingWriterBasics(t *testing.T) {
	text := "Hello world\nThis is a test line\nThree lines total\n"
	var buf bytes.Buffer
	cw := New(&buf, WithLines(), WithWords(), WithCharacters(), WithCharactersNoSpace())

	n, err := io.Copy(cw, strings.NewReader(text))
	if err != nil {
		t.Fatalf("copy error: %v", err)
	}

	if n != int64(len(text)) {
		t.Fatalf("expected written %d bytes, got %d", len(text), n)
	}

	stats := cw.Stats()
	if stats.Lines != 3 {
		t.Errorf("expected 3 lines, got %d", stats.Lines)
	}
	if stats.Words != 10 {
		t.Errorf("expected 10 words, got %d", stats.Words)
	}
	if stats.Characters != int64(len([]rune(text))) {
		t.Errorf("expected %d chars, got %d", len([]rune(text)), stats.Characters)
	}
}

func TestCountingWriterUTF8Chunks(t *testing.T) {
	// "Привет мир!" (Russian text where each Cyrillic rune is 2 bytes)
	russianText := "Привет мир!"
	rawBytes := []byte(russianText)

	var buf bytes.Buffer
	cw := New(&buf, WithWords(), WithCharacters(), WithCharactersNoSpace())

	// Write 1 byte at a time to split every 2-byte UTF-8 rune across chunk boundaries!
	for _, b := range rawBytes {
		if _, err := cw.Write([]byte{b}); err != nil {
			t.Fatalf("write error: %v", err)
		}
	}

	stats := cw.Stats()
	if stats.Words != 2 {
		t.Errorf("expected 2 words, got %d", stats.Words)
	}
	expectedRunes := int64(len([]rune(russianText)))
	if stats.Characters != expectedRunes {
		t.Errorf("expected %d characters, got %d", expectedRunes, stats.Characters)
	}
	expectedNoSpace := expectedRunes - 1 // one space
	if stats.CharactersNoSpc != expectedNoSpace {
		t.Errorf("expected %d characters without space, got %d", expectedNoSpace, stats.CharactersNoSpc)
	}
}
