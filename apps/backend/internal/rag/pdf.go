package rag

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/dslipak/pdf"
)

// ExtractPDFText mengekstrak teks polos dari byte file PDF.
func ExtractPDFText(data []byte) (text string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("pdf parse panic: %v", r)
		}
	}()

	reader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("invalid pdf: %w", err)
	}

	textReader, err := reader.GetPlainText()
	if err != nil {
		return "", fmt.Errorf("extract pdf text: %w", err)
	}

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(textReader); err != nil {
		return "", fmt.Errorf("read pdf text: %w", err)
	}

	trimmed := strings.TrimSpace(SanitizeText(buf.String()))
	if trimmed == "" {
		return "", fmt.Errorf("pdf contains no extractable text (possibly scanned image)")
	}
	return trimmed, nil
}

// SanitizeText membuang byte NUL dan urutan UTF-8 tidak valid agar aman disimpan di PostgreSQL.
func SanitizeText(s string) string {
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "")
	}
	return strings.ReplaceAll(s, "\x00", "")
}
