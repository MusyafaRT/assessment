package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"assessment/backend/internal/model"
	"assessment/backend/internal/rag"
	"assessment/backend/internal/repository"
)

// IngestDocumentInput berisi payload untuk membuat dan mengindeks dokumen RAG.
type IngestDocumentInput struct {
	CourseID   *string
	Title      string
	SourceType model.RagSourceType
	FileName   *string
	MimeType   *string
	Content    string
	Metadata   map[string]any
	CreatedBy  string
}

// RagSearchInput berisi parameter pencarian semantik dokumen RAG.
type RagSearchInput struct {
	Query         string
	TopK          int
	MinSimilarity *float64
	CourseID      *string
	DocumentIDs   []string
}

// RagService mengorkestrasi ingestion, reindexing, dan semantic search dokumen RAG.
type RagService struct {
	repo     repository.RagRepository
	embedder rag.Embedder
	chunker  *rag.Chunker
}

// NewRagService membuat instance RagService baru.
func NewRagService(repo repository.RagRepository, embedder rag.Embedder, chunker *rag.Chunker) *RagService {
	return &RagService{
		repo:     repo,
		embedder: embedder,
		chunker:  chunker,
	}
}

func (s *RagService) Ingest(ctx context.Context, in IngestDocumentInput) (*model.RagDocument, error) {
	in.Content = rag.SanitizeText(in.Content)
	title := strings.TrimSpace(rag.SanitizeText(in.Title))
	if title == "" {
		return nil, fmt.Errorf("%w: title is required", ErrValidation)
	}
	if strings.TrimSpace(in.Content) == "" {
		return nil, fmt.Errorf("%w: content is required", ErrValidation)
	}

	sourceType := in.SourceType
	if sourceType == "" {
		sourceType = model.RagSourceText
	}
	switch sourceType {
	case model.RagSourceText, model.RagSourceMarkdown, model.RagSourcePDF:
	default:
		return nil, fmt.Errorf("%w: invalid source_type %q", ErrValidation, sourceType)
	}

	chunks := s.chunker.Split(in.Content)
	if len(chunks) == 0 {
		return nil, fmt.Errorf("%w: content produced no chunks", ErrValidation)
	}

	meta := in.Metadata
	if meta == nil {
		meta = map[string]any{}
	}

	sum := sha256.Sum256([]byte(in.Content))
	contentHash := hex.EncodeToString(sum[:])

	doc, err := s.repo.CreateDocument(ctx, repository.CreateRagDocumentParams{
		CourseID:       in.CourseID,
		Title:          title,
		SourceType:     sourceType,
		FileName:       in.FileName,
		MimeType:       in.MimeType,
		ContentHash:    contentHash,
		RawContent:     in.Content,
		Status:         model.RagStatusProcessing,
		EmbeddingModel: s.embedder.Model(),
		EmbeddingDim:   s.embedder.Dimensions(),
		Metadata:       meta,
		CreatedBy:      in.CreatedBy,
	})
	if err != nil {
		return nil, mapRepoErr(err, "create rag document")
	}

	return s.embedAndSaveChunks(ctx, doc.ID, chunks)
}

func (s *RagService) Reindex(ctx context.Context, id string) (*model.RagDocument, error) {
	doc, err := s.repo.FindDocumentByID(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "find rag document")
	}

	chunks := s.chunker.Split(doc.RawContent)
	if len(chunks) == 0 {
		return nil, fmt.Errorf("%w: document content produced no chunks", ErrValidation)
	}

	return s.embedAndSaveChunks(ctx, doc.ID, chunks)
}

func (s *RagService) embedAndSaveChunks(ctx context.Context, docID string, chunks []rag.Chunk) (*model.RagDocument, error) {
	texts := make([]string, len(chunks))
	for i, ch := range chunks {
		texts[i] = ch.Content
	}

	vectors, err := s.embedder.EmbedPassages(ctx, texts)
	if err != nil {
		failCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = s.repo.MarkDocumentFailed(failCtx, docID, truncateString(err.Error(), 1000))

		if errors.Is(err, rag.ErrEmbedderNotConfigured) {
			return nil, fmt.Errorf("%w: %v", ErrServiceUnavailable, err)
		}
		return nil, fmt.Errorf("embed document chunks: %w", err)
	}

	chunkParams := make([]repository.CreateRagChunkParams, len(chunks))
	for i, ch := range chunks {
		chunkParams[i] = repository.CreateRagChunkParams{
			ChunkIndex:    ch.Index,
			Content:       ch.Content,
			TokenEstimate: ch.TokenEstimate,
			CharStart:     ch.CharStart,
			CharEnd:       ch.CharEnd,
			Metadata:      map[string]any{},
			Embedding:     vectors[i],
		}
	}

	updated, err := s.repo.ReplaceChunksAndMarkReady(
		ctx, docID, chunkParams, s.embedder.Model(), s.embedder.Dimensions(),
	)
	if err != nil {
		return nil, mapRepoErr(err, "save rag chunks")
	}
	return updated, nil
}

func (s *RagService) GetDocument(ctx context.Context, id string) (*model.RagDocument, error) {
	doc, err := s.repo.FindDocumentByID(ctx, id)
	if err != nil {
		return nil, mapRepoErr(err, "get rag document")
	}
	return doc, nil
}

func (s *RagService) ListDocuments(ctx context.Context, filter repository.RagDocumentFilter) ([]model.RagDocument, error) {
	if filter.Status != nil {
		switch *filter.Status {
		case model.RagStatusPending, model.RagStatusProcessing, model.RagStatusReady, model.RagStatusFailed:
		default:
			return nil, fmt.Errorf("%w: invalid status %q", ErrValidation, *filter.Status)
		}
	}
	docs, err := s.repo.ListDocuments(ctx, filter)
	if err != nil {
		return nil, mapRepoErr(err, "list rag documents")
	}
	return docs, nil
}

func (s *RagService) DeleteDocument(ctx context.Context, id string) error {
	return mapRepoErr(s.repo.DeleteDocument(ctx, id), "delete rag document")
}

func (s *RagService) Search(ctx context.Context, in RagSearchInput) ([]model.RagSearchResult, error) {
	query := strings.TrimSpace(in.Query)
	if query == "" {
		return nil, fmt.Errorf("%w: query is required", ErrValidation)
	}

	topK := in.TopK
	if topK == 0 {
		topK = 5
	}
	if topK < 1 || topK > 20 {
		return nil, fmt.Errorf("%w: top_k must be between 1 and 20", ErrValidation)
	}

	minSim := 0.3
	if in.MinSimilarity != nil {
		minSim = *in.MinSimilarity
	}
	if minSim < 0 || minSim > 1 {
		return nil, fmt.Errorf("%w: min_similarity must be between 0 and 1", ErrValidation)
	}

	queryVec, err := s.embedder.EmbedQuery(ctx, query)
	if err != nil {
		if errors.Is(err, rag.ErrEmbedderNotConfigured) {
			return nil, fmt.Errorf("%w: %v", ErrServiceUnavailable, err)
		}
		return nil, fmt.Errorf("embed search query: %w", err)
	}

	results, err := s.repo.SearchSimilar(ctx, repository.RagSearchParams{
		QueryEmbedding: queryVec,
		CourseID:       in.CourseID,
		DocumentIDs:    in.DocumentIDs,
		MinSimilarity:  minSim,
		TopK:           topK,
	})
	if err != nil {
		return nil, mapRepoErr(err, "search rag documents")
	}
	return results, nil
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}
