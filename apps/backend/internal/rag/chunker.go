package rag

import (
	"fmt"
	"strings"
	"unicode"
)

// Chunk merepresentasikan satu potongan teks beserta posisi rune-nya.
type Chunk struct {
	Index         int
	Content       string
	TokenEstimate int
	CharStart     int
	CharEnd       int
}

// Chunker memecah teks menjadi potongan-potongan berukuran konsisten dengan overlap.
type Chunker struct {
	chunkSize    int
	chunkOverlap int
}

// NewChunker membuat Chunker baru; chunkSize harus > 0 dan 0 <= chunkOverlap < chunkSize.
func NewChunker(chunkSize, chunkOverlap int) (*Chunker, error) {
	if chunkSize <= 0 {
		return nil, fmt.Errorf("chunkSize harus > 0")
	}
	if chunkOverlap < 0 || chunkOverlap >= chunkSize {
		return nil, fmt.Errorf("chunkOverlap harus >= 0 dan < chunkSize")
	}
	return &Chunker{
		chunkSize:    chunkSize,
		chunkOverlap: chunkOverlap,
	}, nil
}

// Split memecah teks UTF-8 menjadi slice Chunk dengan preferensi batas alami.
func (c *Chunker) Split(text string) []Chunk {
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	if strings.TrimSpace(normalized) == "" {
		return nil
	}

	runes := []rune(normalized)
	total := len(runes)
	var chunks []Chunk

	start := 0
	for start < total {
		end := start + c.chunkSize
		if end >= total {
			end = total
		} else {
			end = findNaturalBreak(runes, start, end)
		}

		// Trim whitespace di awal dan akhir window sambil menjaga offset rune akurat.
		trimmedStart := start
		for trimmedStart < end && unicode.IsSpace(runes[trimmedStart]) {
			trimmedStart++
		}
		trimmedEnd := end
		for trimmedEnd > trimmedStart && unicode.IsSpace(runes[trimmedEnd-1]) {
			trimmedEnd--
		}

		if trimmedEnd > trimmedStart {
			content := string(runes[trimmedStart:trimmedEnd])
			tok := (trimmedEnd - trimmedStart) / 4
			if tok < 1 {
				tok = 1
			}
			chunks = append(chunks, Chunk{
				Index:         len(chunks),
				Content:       content,
				TokenEstimate: tok,
				CharStart:     trimmedStart,
				CharEnd:       trimmedEnd,
			})
		}

		if end >= total {
			break
		}

		nextStart := end - c.chunkOverlap
		if nextStart <= start {
			nextStart = start + 1
		}
		start = nextStart
	}

	return chunks
}

// findNaturalBreak mencari batas pemisahan alami di paruh akhir window [start, end].
func findNaturalBreak(runes []rune, start, end int) int {
	minBreak := start + (end-start)/2

	// 1. Paragraf (\n\n)
	for i := end - 1; i > minBreak; i-- {
		if runes[i] == '\n' && runes[i-1] == '\n' {
			return i + 1
		}
	}
	// 2. Baris baru (\n)
	for i := end - 1; i >= minBreak; i-- {
		if runes[i] == '\n' {
			return i + 1
		}
	}
	// 3. Akhir kalimat (". ")
	for i := end - 1; i > minBreak; i-- {
		if runes[i] == ' ' && runes[i-1] == '.' {
			return i + 1
		}
	}
	// 4. Spasi / whitespace
	for i := end - 1; i >= minBreak; i-- {
		if unicode.IsSpace(runes[i]) {
			return i + 1
		}
	}
	return end
}
