package rag

import "testing"

func TestExtractPDFTextInvalidBytes(t *testing.T) {
	if _, err := ExtractPDFText([]byte("not a valid pdf")); err == nil {
		t.Fatal("expected error for invalid PDF bytes")
	}
}
