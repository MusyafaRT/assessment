package model

import "time"

// RagSourceType merepresentasikan jenis sumber dokumen RAG.
type RagSourceType string

const (
	RagSourceText     RagSourceType = "text"
	RagSourceMarkdown RagSourceType = "markdown"
	RagSourcePDF      RagSourceType = "pdf"
)

// RagDocumentStatus merepresentasikan status pemrosesan dokumen RAG.
type RagDocumentStatus string

const (
	RagStatusPending    RagDocumentStatus = "pending"
	RagStatusProcessing RagDocumentStatus = "processing"
	RagStatusReady      RagDocumentStatus = "ready"
	RagStatusFailed     RagDocumentStatus = "failed"
)

// RagDocument merepresentasikan satu dokumen sumber untuk RAG.
type RagDocument struct {
	ID             string            `json:"id"`
	CourseID       *string           `json:"course_id"`
	Title          string            `json:"title"`
	SourceType     RagSourceType     `json:"source_type"`
	FileName       *string           `json:"file_name"`
	MimeType       *string           `json:"mime_type"`
	ContentHash    string            `json:"content_hash"`
	RawContent     string            `json:"-"`
	Status         RagDocumentStatus `json:"status"`
	ErrorMessage   *string           `json:"error_message"`
	ChunkCount     int               `json:"chunk_count"`
	EmbeddingModel string            `json:"embedding_model"`
	EmbeddingDim   int               `json:"embedding_dim"`
	Metadata       map[string]any    `json:"metadata"`
	CreatedBy      string            `json:"created_by"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

// RagChunk merepresentasikan satu potongan teks beserta vector embedding-nya.
type RagChunk struct {
	ID            string         `json:"id"`
	DocumentID    string         `json:"document_id"`
	ChunkIndex    int            `json:"chunk_index"`
	Content       string         `json:"content"`
	TokenEstimate int            `json:"token_estimate"`
	CharStart     int            `json:"char_start"`
	CharEnd       int            `json:"char_end"`
	Metadata      map[string]any `json:"metadata"`
	Embedding     []float32      `json:"-"`
	CreatedAt     time.Time      `json:"created_at"`
}

// RagSearchResult merepresentasikan satu hasil pencarian semantik.
type RagSearchResult struct {
	ChunkID       string         `json:"chunk_id"`
	DocumentID    string         `json:"document_id"`
	DocumentTitle string         `json:"document_title"`
	CourseID      *string        `json:"course_id"`
	ChunkIndex    int            `json:"chunk_index"`
	Content       string         `json:"content"`
	Similarity    float64        `json:"similarity"`
	Metadata      map[string]any `json:"metadata"`
}
