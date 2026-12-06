package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"assessment/backend/internal/model"
	"assessment/backend/internal/rag"
	"assessment/backend/internal/repository"
	"assessment/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type stubRagRepo struct {
	nextID int
}

func (s *stubRagRepo) CreateDocument(_ context.Context, p repository.CreateRagDocumentParams) (*model.RagDocument, error) {
	s.nextID++
	return &model.RagDocument{
		ID:             "doc-id",
		Title:          p.Title,
		SourceType:     p.SourceType,
		FileName:       p.FileName,
		MimeType:       p.MimeType,
		ContentHash:    p.ContentHash,
		RawContent:     p.RawContent,
		Status:         p.Status,
		EmbeddingModel: p.EmbeddingModel,
		EmbeddingDim:   p.EmbeddingDim,
		Metadata:       p.Metadata,
		CreatedBy:      p.CreatedBy,
	}, nil
}

func (s *stubRagRepo) ReplaceChunksAndMarkReady(_ context.Context, documentID string, chunks []repository.CreateRagChunkParams, modelName string, dim int) (*model.RagDocument, error) {
	return &model.RagDocument{
		ID:             documentID,
		Status:         model.RagStatusReady,
		ChunkCount:     len(chunks),
		EmbeddingModel: modelName,
		EmbeddingDim:   dim,
	}, nil
}

func (s *stubRagRepo) MarkDocumentFailed(_ context.Context, _ string, _ string) error { return nil }
func (s *stubRagRepo) FindDocumentByID(_ context.Context, _ string) (*model.RagDocument, error) {
	return nil, repository.ErrNotFound
}
func (s *stubRagRepo) ListDocuments(_ context.Context, _ repository.RagDocumentFilter) ([]model.RagDocument, error) {
	return nil, nil
}
func (s *stubRagRepo) DeleteDocument(_ context.Context, _ string) error { return nil }
func (s *stubRagRepo) SearchSimilar(_ context.Context, _ repository.RagSearchParams) ([]model.RagSearchResult, error) {
	return nil, nil
}

type stubEmbedder struct{}

func (e *stubEmbedder) Model() string   { return "jina-embeddings-v3" }
func (e *stubEmbedder) Dimensions() int { return 512 }
func (e *stubEmbedder) EmbedPassages(_ context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, len(texts))
	for i := range texts {
		out[i] = make([]float32, 512)
	}
	return out, nil
}
func (e *stubEmbedder) EmbedQuery(_ context.Context, _ string) ([]float32, error) {
	return make([]float32, 512), nil
}

func TestRagHandlerUploadMultipleFiles(t *testing.T) {
	gin.SetMode(gin.TestMode)

	chunker, err := rag.NewChunker(200, 20)
	if err != nil {
		t.Fatal(err)
	}
	svc := service.NewRagService(&stubRagRepo{}, &stubEmbedder{}, chunker)
	h := NewRagHandler(svc)

	r := gin.New()
	r.POST("/rag/documents", h.Upload)

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for _, f := range []struct {
		name    string
		content string
	}{
		{"notes.txt", "Ini adalah catatan teks."},
		{"guide.md", "# Panduan\n\nIsi panduan."},
		{"malware.exe", "binary"},
	} {
		fw, err := mw.CreateFormFile("files", f.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write([]byte(f.content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/rag/documents", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp BatchUploadRagResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Total != 3 || resp.Succeeded != 2 || len(resp.Failed) != 1 {
		t.Fatalf("unexpected batch response: %+v", resp)
	}
	if resp.Failed[0].FileName != "malware.exe" {
		t.Fatalf("expected malware.exe to fail, got %q", resp.Failed[0].FileName)
	}
}

func TestRagHandlerUploadMissingFiles(t *testing.T) {
	gin.SetMode(gin.TestMode)
	chunker, _ := rag.NewChunker(200, 20)
	h := NewRagHandler(service.NewRagService(&stubRagRepo{}, &stubEmbedder{}, chunker))

	r := gin.New()
	r.POST("/rag/documents", h.Upload)

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("course_id", "abc")
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/rag/documents", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}
