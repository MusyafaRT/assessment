package service

import (
	"context"
	"errors"
	"testing"

	"assessment/backend/internal/model"
	"assessment/backend/internal/rag"
	"assessment/backend/internal/repository"
)

type fakeRagRepo struct {
	doc           *model.RagDocument
	failedDocID   string
	failedMsg     string
	searchResults []model.RagSearchResult
}

func (f *fakeRagRepo) CreateDocument(_ context.Context, p repository.CreateRagDocumentParams) (*model.RagDocument, error) {
	f.doc = &model.RagDocument{
		ID:             "doc-1",
		Title:          p.Title,
		SourceType:     p.SourceType,
		ContentHash:    p.ContentHash,
		RawContent:     p.RawContent,
		Status:         p.Status,
		EmbeddingModel: p.EmbeddingModel,
		EmbeddingDim:   p.EmbeddingDim,
		Metadata:       p.Metadata,
		CreatedBy:      p.CreatedBy,
	}
	return f.doc, nil
}

func (f *fakeRagRepo) ReplaceChunksAndMarkReady(_ context.Context, _ string, chunks []repository.CreateRagChunkParams, modelName string, dim int) (*model.RagDocument, error) {
	f.doc.Status = model.RagStatusReady
	f.doc.ChunkCount = len(chunks)
	f.doc.EmbeddingModel = modelName
	f.doc.EmbeddingDim = dim
	return f.doc, nil
}

func (f *fakeRagRepo) MarkDocumentFailed(_ context.Context, documentID string, errMsg string) error {
	f.failedDocID = documentID
	f.failedMsg = errMsg
	if f.doc != nil {
		f.doc.Status = model.RagStatusFailed
		f.doc.ErrorMessage = &errMsg
	}
	return nil
}

func (f *fakeRagRepo) FindDocumentByID(_ context.Context, id string) (*model.RagDocument, error) {
	if f.doc == nil || f.doc.ID != id {
		return nil, repository.ErrNotFound
	}
	return f.doc, nil
}

func (f *fakeRagRepo) ListDocuments(_ context.Context, _ repository.RagDocumentFilter) ([]model.RagDocument, error) {
	if f.doc == nil {
		return []model.RagDocument{}, nil
	}
	return []model.RagDocument{*f.doc}, nil
}

func (f *fakeRagRepo) DeleteDocument(_ context.Context, _ string) error {
	return nil
}

func (f *fakeRagRepo) SearchSimilar(_ context.Context, _ repository.RagSearchParams) ([]model.RagSearchResult, error) {
	return f.searchResults, nil
}

type fakeEmbedder struct {
	err error
}

func (e *fakeEmbedder) Model() string   { return "jina-embeddings-v3" }
func (e *fakeEmbedder) Dimensions() int { return 512 }
func (e *fakeEmbedder) EmbedPassages(_ context.Context, texts []string) ([][]float32, error) {
	if e.err != nil {
		return nil, e.err
	}
	out := make([][]float32, len(texts))
	for i := range texts {
		out[i] = make([]float32, 512)
	}
	return out, nil
}
func (e *fakeEmbedder) EmbedQuery(_ context.Context, _ string) ([]float32, error) {
	if e.err != nil {
		return nil, e.err
	}
	return make([]float32, 512), nil
}

func TestRagServiceIngestAndReindex(t *testing.T) {
	chunker, err := rag.NewChunker(100, 20)
	if err != nil {
		t.Fatal(err)
	}

	repo := &fakeRagRepo{}
	svc := NewRagService(repo, &fakeEmbedder{}, chunker)

	doc, err := svc.Ingest(context.Background(), IngestDocumentInput{
		Title:     "Modul 1",
		Content:   "Ini adalah materi pembelajaran tentang basis data vektor.",
		CreatedBy: "user-1",
	})
	if err != nil {
		t.Fatalf("Ingest failed: %v", err)
	}
	if doc.Status != model.RagStatusReady || doc.ChunkCount != 1 {
		t.Fatalf("unexpected doc state: status=%s chunks=%d", doc.Status, doc.ChunkCount)
	}

	reindexed, err := svc.Reindex(context.Background(), "doc-1")
	if err != nil {
		t.Fatalf("Reindex failed: %v", err)
	}
	if reindexed.Status != model.RagStatusReady {
		t.Fatalf("expected ready after reindex, got %s", reindexed.Status)
	}
}

func TestRagServiceIngestFailureMarksFailed(t *testing.T) {
	chunker, _ := rag.NewChunker(100, 20)
	repo := &fakeRagRepo{}
	svc := NewRagService(repo, &fakeEmbedder{err: rag.ErrEmbedderNotConfigured}, chunker)

	_, err := svc.Ingest(context.Background(), IngestDocumentInput{
		Title:     "Modul 2",
		Content:   "Konten uji gagal",
		CreatedBy: "user-1",
	})
	if !errors.Is(err, ErrServiceUnavailable) {
		t.Fatalf("expected ErrServiceUnavailable, got %v", err)
	}
	if repo.failedDocID != "doc-1" || repo.failedMsg == "" {
		t.Fatalf("expected document to be marked failed, got id=%q msg=%q", repo.failedDocID, repo.failedMsg)
	}
}

func TestRagServiceSearchValidation(t *testing.T) {
	chunker, _ := rag.NewChunker(100, 20)
	repo := &fakeRagRepo{
		searchResults: []model.RagSearchResult{{ChunkID: "c1", Similarity: 0.85}},
	}
	svc := NewRagService(repo, &fakeEmbedder{}, chunker)

	if _, err := svc.Search(context.Background(), RagSearchInput{Query: "   "}); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation for empty query, got %v", err)
	}
	if _, err := svc.Search(context.Background(), RagSearchInput{Query: "ok", TopK: 25}); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation for top_k > 20, got %v", err)
	}

	res, err := svc.Search(context.Background(), RagSearchInput{Query: "apa itu vektor?"})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(res) != 1 || res[0].ChunkID != "c1" {
		t.Fatalf("unexpected search results: %+v", res)
	}
}
