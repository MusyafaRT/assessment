package rag

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ErrEmbedderNotConfigured dikembalikan ketika Jina API key belum diisi.
var ErrEmbedderNotConfigured = errors.New("jina api key is not configured")

const (
	defaultJinaBatchSize = 32
	maxRetryAttempts     = 3
)

// Embedder mendefinisikan kontrak generator vector embedding.
type Embedder interface {
	Model() string
	Dimensions() int
	EmbedPassages(ctx context.Context, texts []string) ([][]float32, error)
	EmbedQuery(ctx context.Context, text string) ([]float32, error)
}

// JinaEmbedder memanggil Jina Embeddings API (jina-embeddings-v3).
type JinaEmbedder struct {
	apiKey     string
	baseURL    string
	model      string
	dimensions int
	batchSize  int
	httpClient *http.Client
}

// NewJinaEmbedder membuat instance JinaEmbedder baru.
func NewJinaEmbedder(apiKey, baseURL, model string, dimensions int, httpClient *http.Client) *JinaEmbedder {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	if baseURL == "" {
		baseURL = "https://api.jina.ai/v1/embeddings"
	}
	if model == "" {
		model = "jina-embeddings-v3"
	}
	return &JinaEmbedder{
		apiKey:     apiKey,
		baseURL:    baseURL,
		model:      model,
		dimensions: dimensions,
		batchSize:  defaultJinaBatchSize,
		httpClient: httpClient,
	}
}

func (e *JinaEmbedder) Model() string {
	return e.model
}

func (e *JinaEmbedder) Dimensions() int {
	return e.dimensions
}

// EmbedPassages menghasilkan embedding untuk potongan dokumen (task: retrieval.passage).
func (e *JinaEmbedder) EmbedPassages(ctx context.Context, texts []string) ([][]float32, error) {
	if e.apiKey == "" {
		return nil, ErrEmbedderNotConfigured
	}
	if len(texts) == 0 {
		return nil, nil
	}

	result := make([][]float32, 0, len(texts))
	for start := 0; start < len(texts); start += e.batchSize {
		end := start + e.batchSize
		if end > len(texts) {
			end = len(texts)
		}
		vecs, err := e.embedBatch(ctx, "retrieval.passage", texts[start:end])
		if err != nil {
			return nil, err
		}
		result = append(result, vecs...)
	}
	return result, nil
}

// EmbedQuery menghasilkan embedding untuk query pencarian (task: retrieval.query).
func (e *JinaEmbedder) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	if e.apiKey == "" {
		return nil, ErrEmbedderNotConfigured
	}
	vecs, err := e.embedBatch(ctx, "retrieval.query", []string{text})
	if err != nil {
		return nil, err
	}
	if len(vecs) != 1 {
		return nil, fmt.Errorf("expected 1 query embedding, got %d", len(vecs))
	}
	return vecs[0], nil
}

type jinaEmbedRequest struct {
	Model      string   `json:"model"`
	Task       string   `json:"task"`
	Dimensions int      `json:"dimensions"`
	Normalized bool     `json:"normalized"`
	Input      []string `json:"input"`
}

type jinaEmbedResponse struct {
	Data []struct {
		Index     int       `json:"index"`
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

func (e *JinaEmbedder) embedBatch(ctx context.Context, task string, inputs []string) ([][]float32, error) {
	payload, err := json.Marshal(jinaEmbedRequest{
		Model:      e.model,
		Task:       task,
		Dimensions: e.dimensions,
		Normalized: true,
		Input:      inputs,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal jina request: %w", err)
	}

	backoffs := []time.Duration{200 * time.Millisecond, 500 * time.Millisecond}
	var lastErr error

	for attempt := 0; attempt < maxRetryAttempts; attempt++ {
		if attempt > 0 {
			wait := backoffs[attempt-1]
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, ctx.Err()
			case <-timer.C:
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.baseURL, bytes.NewReader(payload))
		if err != nil {
			return nil, fmt.Errorf("create jina request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+e.apiKey)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")

		resp, err := e.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("call jina api: %w", err)
			continue
		}

		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			lastErr = fmt.Errorf("read jina response: %w", readErr)
			continue
		}

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= http.StatusInternalServerError {
			lastErr = fmt.Errorf("jina api temporary error (status %d): %s", resp.StatusCode, string(body))
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("jina api error (status %d): %s", resp.StatusCode, string(body))
		}

		var parsed jinaEmbedResponse
		if err := json.Unmarshal(body, &parsed); err != nil {
			return nil, fmt.Errorf("decode jina response: %w", err)
		}
		if len(parsed.Data) != len(inputs) {
			return nil, fmt.Errorf("jina response count mismatch: got %d, want %d", len(parsed.Data), len(inputs))
		}

		out := make([][]float32, len(inputs))
		for _, item := range parsed.Data {
			if item.Index < 0 || item.Index >= len(inputs) {
				return nil, fmt.Errorf("jina response invalid index %d", item.Index)
			}
			if len(item.Embedding) != e.dimensions {
				return nil, fmt.Errorf("jina embedding dimension mismatch at index %d: got %d, want %d", item.Index, len(item.Embedding), e.dimensions)
			}
			out[item.Index] = item.Embedding
		}
		return out, nil
	}

	return nil, lastErr
}
