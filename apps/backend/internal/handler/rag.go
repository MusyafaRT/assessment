package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"assessment/backend/internal/middleware"
	"assessment/backend/internal/model"
	"assessment/backend/internal/rag"
	"assessment/backend/internal/repository"
	"assessment/backend/internal/service"

	"github.com/gin-gonic/gin"
)

const (
	maxRagUploadBytes = 10 << 20 // 10 MiB per file
	maxRagUploadFiles = 20
)

// RagHandler menangani endpoint RAG document & semantic search.
type RagHandler struct {
	service *service.RagService
}

// NewRagHandler membuat instance RagHandler baru.
func NewRagHandler(s *service.RagService) *RagHandler {
	return &RagHandler{service: s}
}

// CreateRagDocumentRequest payload pembuatan dokumen RAG via JSON.
type CreateRagDocumentRequest struct {
	CourseID   *string             `json:"course_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Title      string              `json:"title" binding:"required" example:"Modul 1: Aljabar Linear"`
	SourceType model.RagSourceType `json:"source_type" example:"markdown"`
	FileName   *string             `json:"file_name" example:"modul-1.md"`
	MimeType   *string             `json:"mime_type" example:"text/markdown"`
	Content    string              `json:"content" binding:"required" example:"Matriks adalah susunan bilangan..."`
	Metadata   map[string]any      `json:"metadata"`
}

// BatchUploadRagItemError merepresentasikan error per file saat batch upload.
type BatchUploadRagItemError struct {
	FileName string `json:"file_name"`
	Error    string `json:"error"`
}

// BatchUploadRagResponse payload respons upload satu atau lebih dokumen RAG.
type BatchUploadRagResponse struct {
	Documents []*model.RagDocument      `json:"documents"`
	Failed    []BatchUploadRagItemError `json:"failed"`
	Total     int                       `json:"total"`
	Succeeded int                       `json:"succeeded"`
}

// SearchRagRequest payload pencarian semantik RAG.
type SearchRagRequest struct {
	Query         string   `json:"query" binding:"required" example:"Apa itu matriks identitas?"`
	TopK          int      `json:"top_k" example:"5"`
	MinSimilarity *float64 `json:"min_similarity" example:"0.3"`
	CourseID      *string  `json:"course_id"`
	DocumentIDs   []string `json:"document_ids"`
}

// SearchRagResponse payload respons pencarian semantik RAG.
type SearchRagResponse struct {
	Results []model.RagSearchResult `json:"results"`
	Count   int                     `json:"count"`
}

// Upload mengunggah satu atau lebih file dokumen RAG (.txt, .md, .markdown, .pdf) dan langsung mengindeksnya.
//
//	@Summary		Upload and index one or more RAG documents
//	@Tags			rag
//	@Security		BearerAuth
//	@Accept			mpfd
//	@Produce		json
//	@Param			files		formData	file	true	"Document files (.txt, .md, .markdown, .pdf); supports multiple files"
//	@Param			course_id	formData	string	false	"Optional course ID"
//	@Param			metadata	formData	string	false	"Optional JSON metadata object"
//	@Success		201			{object}	BatchUploadRagResponse
//	@Failure		400			{object}	map[string]string
//	@Failure		503			{object}	map[string]string
//	@Router			/rag/documents [post]
func (h *RagHandler) Upload(c *gin.Context) {
	userID, _ := middleware.UserIDFromContext(c)

	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "multipart/form-data is required"})
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		files = form.File["file"]
	}
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "at least one file is required in 'files'"})
		return
	}
	if len(files) > maxRagUploadFiles {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("maximum %d files per upload", maxRagUploadFiles)})
		return
	}

	var courseID *string
	if cid := strings.TrimSpace(c.PostForm("course_id")); cid != "" {
		courseID = &cid
	}

	var metadata map[string]any
	if metaStr := strings.TrimSpace(c.PostForm("metadata")); metaStr != "" {
		if err := json.Unmarshal([]byte(metaStr), &metadata); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid metadata JSON"})
			return
		}
	}

	docs := []*model.RagDocument{}
	failed := []BatchUploadRagItemError{}
	hasServiceUnavailable := false

	for _, fh := range files {
		in, extractErr := extractUploadInput(fh, courseID, metadata, userID)
		if extractErr != "" {
			failed = append(failed, BatchUploadRagItemError{
				FileName: fh.Filename,
				Error:    extractErr,
			})
			continue
		}

		doc, err := h.service.Ingest(c.Request.Context(), in)
		if err != nil {
			if errors.Is(err, service.ErrServiceUnavailable) {
				hasServiceUnavailable = true
			}
			failed = append(failed, BatchUploadRagItemError{
				FileName: fh.Filename,
				Error:    err.Error(),
			})
			continue
		}
		docs = append(docs, doc)
	}

	resp := BatchUploadRagResponse{
		Documents: docs,
		Failed:    failed,
		Total:     len(files),
		Succeeded: len(docs),
	}

	switch {
	case len(docs) > 0:
		c.JSON(http.StatusCreated, resp)
	case hasServiceUnavailable:
		c.JSON(http.StatusServiceUnavailable, resp)
	default:
		c.JSON(http.StatusBadRequest, resp)
	}
}

func extractUploadInput(fh *multipart.FileHeader, courseID *string, metadata map[string]any, userID string) (service.IngestDocumentInput, string) {
	var in service.IngestDocumentInput

	if fh.Size > maxRagUploadBytes {
		return in, "file size exceeds 10 MiB limit"
	}

	ext := strings.ToLower(filepath.Ext(fh.Filename))
	switch ext {
	case ".txt", ".md", ".markdown", ".pdf":
	default:
		return in, "unsupported file extension; allowed: .txt, .md, .markdown, .pdf"
	}

	f, err := fh.Open()
	if err != nil {
		return in, "failed to open uploaded file"
	}
	defer f.Close()

	rawBytes, err := io.ReadAll(io.LimitReader(f, maxRagUploadBytes+1))
	if err != nil {
		return in, "failed to read uploaded file"
	}
	if len(rawBytes) > maxRagUploadBytes {
		return in, "file size exceeds 10 MiB limit"
	}

	var sourceType model.RagSourceType
	var mimeType string
	var content string

	switch ext {
	case ".txt":
		if !utf8.Valid(rawBytes) {
			return in, "uploaded file must be valid UTF-8 text"
		}
		sourceType = model.RagSourceText
		mimeType = "text/plain"
		content = string(rawBytes)
	case ".md", ".markdown":
		if !utf8.Valid(rawBytes) {
			return in, "uploaded file must be valid UTF-8 text"
		}
		sourceType = model.RagSourceMarkdown
		mimeType = "text/markdown"
		content = string(rawBytes)
	case ".pdf":
		extracted, err := rag.ExtractPDFText(rawBytes)
		if err != nil {
			return in, err.Error()
		}
		sourceType = model.RagSourcePDF
		mimeType = "application/pdf"
		content = extracted
	}

	title := strings.TrimSpace(strings.TrimSuffix(fh.Filename, filepath.Ext(fh.Filename)))
	if title == "" {
		title = fh.Filename
	}
	fileName := fh.Filename

	in = service.IngestDocumentInput{
		CourseID:   courseID,
		Title:      title,
		SourceType: sourceType,
		FileName:   &fileName,
		MimeType:   &mimeType,
		Content:    content,
		Metadata:   metadata,
		CreatedBy:  userID,
	}
	return in, ""
}

// CreateText membuat dokumen RAG baru dari payload JSON teks mentah dan langsung mengindeksnya.
//
//	@Summary		Create and index RAG document from JSON text
//	@Tags			rag
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		CreateRagDocumentRequest	true	"Data dokumen RAG"
//	@Success		201		{object}	model.RagDocument
//	@Failure		400		{object}	map[string]string
//	@Failure		503		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/rag/documents/text [post]
func (h *RagHandler) CreateText(c *gin.Context) {
	userID, _ := middleware.UserIDFromContext(c)

	var req CreateRagDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	doc, err := h.service.Ingest(c.Request.Context(), service.IngestDocumentInput{
		CourseID:   req.CourseID,
		Title:      req.Title,
		SourceType: req.SourceType,
		FileName:   req.FileName,
		MimeType:   req.MimeType,
		Content:    req.Content,
		Metadata:   req.Metadata,
		CreatedBy:  userID,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, doc)
}

// List mengembalikan daftar dokumen RAG.
//
//	@Summary	List RAG documents
//	@Tags		rag
//	@Security	BearerAuth
//	@Produce	json
//	@Param		course_id	query		string	false	"Filter by course ID"
//	@Param		status		query		string	false	"Filter by status (pending, processing, ready, failed)"
//	@Success	200			{array}		model.RagDocument
//	@Failure	400			{object}	map[string]string
//	@Failure	500			{object}	map[string]string
//	@Router		/rag/documents [get]
func (h *RagHandler) List(c *gin.Context) {
	var filter repository.RagDocumentFilter
	if cid := strings.TrimSpace(c.Query("course_id")); cid != "" {
		filter.CourseID = &cid
	}
	if st := strings.TrimSpace(c.Query("status")); st != "" {
		s := model.RagDocumentStatus(st)
		filter.Status = &s
	}

	docs, err := h.service.ListDocuments(c.Request.Context(), filter)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, docs)
}

// Get mengembalikan detail satu dokumen RAG.
//
//	@Summary	Get RAG document
//	@Tags		rag
//	@Security	BearerAuth
//	@Produce	json
//	@Param		id	path		string	true	"Document ID"
//	@Success	200	{object}	model.RagDocument
//	@Failure	400	{object}	map[string]string
//	@Failure	404	{object}	map[string]string
//	@Router		/rag/documents/{id} [get]
func (h *RagHandler) Get(c *gin.Context) {
	doc, err := h.service.GetDocument(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, doc)
}

// Reindex mengulang chunking dan embedding dari raw_content dokumen RAG.
//
//	@Summary	Reindex RAG document
//	@Tags		rag
//	@Security	BearerAuth
//	@Produce	json
//	@Param		id	path		string	true	"Document ID"
//	@Success	200	{object}	model.RagDocument
//	@Failure	404	{object}	map[string]string
//	@Failure	503	{object}	map[string]string
//	@Router		/rag/documents/{id}/reindex [post]
func (h *RagHandler) Reindex(c *gin.Context) {
	doc, err := h.service.Reindex(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, doc)
}

// Delete menghapus dokumen RAG beserta seluruh chunk-nya.
//
//	@Summary	Delete RAG document
//	@Tags		rag
//	@Security	BearerAuth
//	@Param		id	path	string	true	"Document ID"
//	@Success	204
//	@Failure	404	{object}	map[string]string
//	@Router		/rag/documents/{id} [delete]
func (h *RagHandler) Delete(c *gin.Context) {
	if err := h.service.DeleteDocument(c.Request.Context(), c.Param("id")); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// Search mencari potongan dokumen paling relevan menggunakan cosine similarity.
//
//	@Summary	Semantic search RAG documents
//	@Tags		rag
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		request	body		SearchRagRequest	true	"Query pencarian"
//	@Success	200		{object}	SearchRagResponse
//	@Failure	400		{object}	map[string]string
//	@Failure	503		{object}	map[string]string
//	@Router		/rag/search [post]
func (h *RagHandler) Search(c *gin.Context) {
	var req SearchRagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	results, err := h.service.Search(c.Request.Context(), service.RagSearchInput{
		Query:         req.Query,
		TopK:          req.TopK,
		MinSimilarity: req.MinSimilarity,
		CourseID:      req.CourseID,
		DocumentIDs:   req.DocumentIDs,
	})
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, SearchRagResponse{
		Results: results,
		Count:   len(results),
	})
}
