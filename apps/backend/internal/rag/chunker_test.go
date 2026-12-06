package rag

import (
	"strings"
	"testing"
)

func TestNewChunkerValidation(t *testing.T) {
	if _, err := NewChunker(0, 0); err == nil {
		t.Fatal("expected error for chunkSize <= 0")
	}
	if _, err := NewChunker(100, -1); err == nil {
		t.Fatal("expected error for negative chunkOverlap")
	}
	if _, err := NewChunker(100, 100); err == nil {
		t.Fatal("expected error for chunkOverlap >= chunkSize")
	}
}

func TestChunkerSplitEmpty(t *testing.T) {
	c, err := NewChunker(100, 20)
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Split("   \n\t  "); len(got) != 0 {
		t.Fatalf("expected 0 chunks, got %d", len(got))
	}
}

func TestChunkerSplitSingleAndMultiParagraph(t *testing.T) {
	c, err := NewChunker(60, 10)
	if err != nil {
		t.Fatal(err)
	}

	single := "Matriks identitas adalah matriks persegi dengan diagonal utama bernilai satu."
	// 76 runes -> should split into 2 chunks cleanly
	chunks := c.Split(single)
	if len(chunks) < 2 {
		t.Fatalf("expected >= 2 chunks, got %d", len(chunks))
	}
	for i, ch := range chunks {
		if ch.Index != i {
			t.Fatalf("expected index %d, got %d", i, ch.Index)
		}
		if ch.CharEnd <= ch.CharStart {
			t.Fatalf("invalid char range [%d, %d)", ch.CharStart, ch.CharEnd)
		}
		if ch.TokenEstimate < 1 {
			t.Fatalf("expected TokenEstimate >= 1, got %d", ch.TokenEstimate)
		}
	}

	// Multi-paragraph UTF-8 text (Indonesian + emoji)
	text := "Paragraf pertama tentang algoritma pencarian.\n\nParagraf kedua membahas vektor 🚀 dan embedding."
	multi := c.Split(text)
	if len(multi) < 2 {
		t.Fatalf("expected >= 2 chunks for multi-paragraph text, got %d", len(multi))
	}
	if !strings.Contains(multi[0].Content, "Paragraf pertama") {
		t.Fatalf("unexpected first chunk: %q", multi[0].Content)
	}
}
