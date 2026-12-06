package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"assessment/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
)

// CreateRagDocumentParams berisi parameter pembuatan baris rag_documents.
type CreateRagDocumentParams struct {
	CourseID       *string
	Title          string
	SourceType     model.RagSourceType
	FileName       *string
	MimeType       *string
	ContentHash    string
	RawContent     string
	Status         model.RagDocumentStatus
	EmbeddingModel string
	EmbeddingDim   int
	Metadata       map[string]any
	CreatedBy      string
}

// CreateRagChunkParams berisi parameter pembuatan satu baris rag_chunks.
type CreateRagChunkParams struct {
	ChunkIndex    int
	Content       string
	TokenEstimate int
	CharStart     int
	CharEnd       int
	Metadata      map[string]any
	Embedding     []float32
}

// RagDocumentFilter berisi filter opsional untuk daftar dokumen RAG.
type RagDocumentFilter struct {
	CourseID *string
	Status   *model.RagDocumentStatus
}

// RagSearchParams berisi parameter pencarian kemiripan vector.
type RagSearchParams struct {
	QueryEmbedding []float32
	CourseID       *string
	DocumentIDs    []string
	MinSimilarity  float64
	TopK           int
}

// RagRepository mendefinisikan akses data untuk rag_documents dan rag_chunks.
type RagRepository interface {
	CreateDocument(ctx context.Context, params CreateRagDocumentParams) (*model.RagDocument, error)
	ReplaceChunksAndMarkReady(ctx context.Context, documentID string, chunks []CreateRagChunkParams, embeddingModel string, embeddingDim int) (*model.RagDocument, error)
	MarkDocumentFailed(ctx context.Context, documentID string, errMsg string) error
	FindDocumentByID(ctx context.Context, id string) (*model.RagDocument, error)
	ListDocuments(ctx context.Context, filter RagDocumentFilter) ([]model.RagDocument, error)
	DeleteDocument(ctx context.Context, id string) error
	SearchSimilar(ctx context.Context, params RagSearchParams) ([]model.RagSearchResult, error)
}

type ragRepository struct {
	pool *pgxpool.Pool
}

// NewRagRepository membuat instance RagRepository berbasis pgxpool.
func NewRagRepository(pool *pgxpool.Pool) RagRepository {
	return &ragRepository{pool: pool}
}

const ragDocColumns = `id::text, course_id::text, title, source_type::text, file_name, mime_type, content_hash, raw_content, status::text, error_message, chunk_count, embedding_model, embedding_dim, metadata, created_by::text, created_at, updated_at`

func scanRagDocument(row pgx.Row) (*model.RagDocument, error) {
	var d model.RagDocument
	var sourceType, status string
	var metaRaw []byte

	err := row.Scan(
		&d.ID, &d.CourseID, &d.Title, &sourceType, &d.FileName, &d.MimeType,
		&d.ContentHash, &d.RawContent, &status, &d.ErrorMessage, &d.ChunkCount,
		&d.EmbeddingModel, &d.EmbeddingDim, &metaRaw, &d.CreatedBy,
		&d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	d.SourceType = model.RagSourceType(sourceType)
	d.Status = model.RagDocumentStatus(status)
	d.Metadata = unmarshalMeta(metaRaw)
	return &d, nil
}

func marshalMeta(m map[string]any) ([]byte, error) {
	if m == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(m)
}

func unmarshalMeta(raw []byte) map[string]any {
	if len(raw) == 0 {
		return map[string]any{}
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil || out == nil {
		return map[string]any{}
	}
	return out
}

func (r *ragRepository) CreateDocument(ctx context.Context, params CreateRagDocumentParams) (*model.RagDocument, error) {
	metaBytes, err := marshalMeta(params.Metadata)
	if err != nil {
		return nil, fmt.Errorf("marshal document metadata: %w", err)
	}

	row := r.pool.QueryRow(ctx, `
		INSERT INTO rag_documents (
			course_id, title, source_type, file_name, mime_type,
			content_hash, raw_content, status, embedding_model, embedding_dim,
			metadata, created_by
		)
		VALUES (
			$1::uuid, $2, $3::rag_source_type, $4, $5,
			$6, $7, $8::rag_document_status, $9, $10,
			$11::jsonb, $12::uuid
		)
		RETURNING `+ragDocColumns,
		params.CourseID, params.Title, string(params.SourceType), params.FileName, params.MimeType,
		params.ContentHash, params.RawContent, string(params.Status), params.EmbeddingModel, params.EmbeddingDim,
		metaBytes, params.CreatedBy,
	)

	doc, err := scanRagDocument(row)
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("create rag document: %w", err))
	}
	return doc, nil
}

func (r *ragRepository) ReplaceChunksAndMarkReady(ctx context.Context, documentID string, chunks []CreateRagChunkParams, embeddingModel string, embeddingDim int) (*model.RagDocument, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM rag_chunks WHERE document_id = $1::uuid`, documentID); err != nil {
		return nil, mapPgErr(fmt.Errorf("delete old rag chunks: %w", err))
	}

	if len(chunks) > 0 {
		batch := &pgx.Batch{}
		for _, c := range chunks {
			metaBytes, err := marshalMeta(c.Metadata)
			if err != nil {
				return nil, fmt.Errorf("marshal chunk metadata: %w", err)
			}
			batch.Queue(`
				INSERT INTO rag_chunks (
					document_id, chunk_index, content, token_estimate,
					char_start, char_end, metadata, embedding
				)
				VALUES ($1::uuid, $2, $3, $4, $5, $6, $7::jsonb, $8)`,
				documentID, c.ChunkIndex, c.Content, c.TokenEstimate,
				c.CharStart, c.CharEnd, metaBytes, pgvector.NewVector(c.Embedding),
			)
		}

		br := tx.SendBatch(ctx, batch)
		for range chunks {
			if _, err := br.Exec(); err != nil {
				br.Close()
				return nil, mapPgErr(fmt.Errorf("insert rag chunk: %w", err))
			}
		}
		if err := br.Close(); err != nil {
			return nil, mapPgErr(fmt.Errorf("close rag chunk batch: %w", err))
		}
	}

	row := tx.QueryRow(ctx, `
		UPDATE rag_documents
		SET status          = 'ready',
			error_message   = NULL,
			chunk_count     = $2,
			embedding_model = $3,
			embedding_dim   = $4,
			updated_at      = now()
		WHERE id = $1::uuid
		RETURNING `+ragDocColumns,
		documentID, len(chunks), embeddingModel, embeddingDim,
	)

	doc, err := scanRagDocument(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("mark rag document ready: %w", err))
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit rag chunks tx: %w", err)
	}
	return doc, nil
}

func (r *ragRepository) MarkDocumentFailed(ctx context.Context, documentID string, errMsg string) error {
	ct, err := r.pool.Exec(ctx, `
		UPDATE rag_documents
		SET status        = 'failed',
			error_message = $2,
			updated_at    = now()
		WHERE id = $1::uuid`,
		documentID, errMsg,
	)
	if err != nil {
		return mapPgErr(fmt.Errorf("mark rag document failed: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ragRepository) FindDocumentByID(ctx context.Context, id string) (*model.RagDocument, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT `+ragDocColumns+` FROM rag_documents WHERE id = $1::uuid`,
		id,
	)
	doc, err := scanRagDocument(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("find rag document by id: %w", err))
	}
	return doc, nil
}

func (r *ragRepository) ListDocuments(ctx context.Context, filter RagDocumentFilter) ([]model.RagDocument, error) {
	var statusStr *string
	if filter.Status != nil {
		s := string(*filter.Status)
		statusStr = &s
	}

	rows, err := r.pool.Query(ctx, `
		SELECT `+ragDocColumns+`
		FROM rag_documents
		WHERE ($1::uuid IS NULL OR course_id = $1::uuid)
		  AND ($2::rag_document_status IS NULL OR status = $2::rag_document_status)
		ORDER BY created_at DESC`,
		filter.CourseID, statusStr,
	)
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("list rag documents: %w", err))
	}
	defer rows.Close()

	out := []model.RagDocument{}
	for rows.Next() {
		doc, err := scanRagDocument(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *doc)
	}
	return out, rows.Err()
}

func (r *ragRepository) DeleteDocument(ctx context.Context, id string) error {
	ct, err := r.pool.Exec(ctx, `DELETE FROM rag_documents WHERE id = $1::uuid`, id)
	if err != nil {
		return mapPgErr(fmt.Errorf("delete rag document: %w", err))
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ragRepository) SearchSimilar(ctx context.Context, params RagSearchParams) ([]model.RagSearchResult, error) {
	docIDs := params.DocumentIDs
	if docIDs == nil {
		docIDs = []string{}
	}

	rows, err := r.pool.Query(ctx, `
		SELECT c.id::text, c.document_id::text, d.title, d.course_id::text,
			   c.chunk_index, c.content, c.metadata,
			   1 - (c.embedding <=> $1) AS similarity
		FROM rag_chunks c
		JOIN rag_documents d ON d.id = c.document_id
		WHERE d.status = 'ready'
		  AND ($2::uuid IS NULL OR d.course_id = $2::uuid)
		  AND (cardinality($3::uuid[]) = 0 OR c.document_id = ANY($3::uuid[]))
		  AND (1 - (c.embedding <=> $1)) >= $4
		ORDER BY c.embedding <=> $1 ASC
		LIMIT $5`,
		pgvector.NewVector(params.QueryEmbedding),
		params.CourseID,
		docIDs,
		params.MinSimilarity,
		params.TopK,
	)
	if err != nil {
		return nil, mapPgErr(fmt.Errorf("search rag chunks: %w", err))
	}
	defer rows.Close()

	out := []model.RagSearchResult{}
	for rows.Next() {
		var item model.RagSearchResult
		var metaRaw []byte
		if err := rows.Scan(
			&item.ChunkID, &item.DocumentID, &item.DocumentTitle, &item.CourseID,
			&item.ChunkIndex, &item.Content, &metaRaw, &item.Similarity,
		); err != nil {
			return nil, err
		}
		item.Metadata = unmarshalMeta(metaRaw)
		out = append(out, item)
	}
	return out, rows.Err()
}
