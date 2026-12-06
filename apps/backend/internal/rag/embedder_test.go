package rag

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestJinaEmbedderNotConfigured(t *testing.T) {
	emb := NewJinaEmbedder("", "", "jina-embeddings-v3", 4, nil)
	if _, err := emb.EmbedPassages(context.Background(), []string{"halo"}); !errors.Is(err, ErrEmbedderNotConfigured) {
		t.Fatalf("expected ErrEmbedderNotConfigured, got %v", err)
	}
	if _, err := emb.EmbedQuery(context.Background(), "halo"); !errors.Is(err, ErrEmbedderNotConfigured) {
		t.Fatalf("expected ErrEmbedderNotConfigured, got %v", err)
	}
}

func TestJinaEmbedderPassagesAndQuery(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected Authorization header: %q", got)
		}

		var req jinaEmbedRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.Model != "jina-embeddings-v3" || req.Dimensions != 4 || !req.Normalized {
			t.Fatalf("unexpected request params: %+v", req)
		}

		type item struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		}
		data := make([]item, len(req.Input))
		// Return in reverse order to verify index sorting
		for i := range req.Input {
			rev := len(req.Input) - 1 - i
			data[i] = item{
				Index:     rev,
				Embedding: []float32{float32(rev), 0.1, 0.2, 0.3},
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	defer srv.Close()

	emb := NewJinaEmbedder("test-key", srv.URL, "jina-embeddings-v3", 4, srv.Client())

	// Batching test: 35 inputs > defaultJinaBatchSize (32) -> 2 HTTP calls
	inputs := make([]string, 35)
	for i := range inputs {
		inputs[i] = "teks"
	}
	vecs, err := emb.EmbedPassages(context.Background(), inputs)
	if err != nil {
		t.Fatalf("EmbedPassages failed: %v", err)
	}
	if len(vecs) != 35 {
		t.Fatalf("expected 35 vectors, got %d", len(vecs))
	}
	if calls.Load() != 2 {
		t.Fatalf("expected 2 batched calls, got %d", calls.Load())
	}

	qVec, err := emb.EmbedQuery(context.Background(), "pertanyaan")
	if err != nil {
		t.Fatalf("EmbedQuery failed: %v", err)
	}
	if len(qVec) != 4 {
		t.Fatalf("expected 4 dims, got %d", len(qVec))
	}
}

func TestJinaEmbedderRetryAndDimMismatch(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"rate limited"}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"index": 0, "embedding": []float32{0.1, 0.2, 0.3, 0.4}},
			},
		})
	}))
	defer srv.Close()

	emb := NewJinaEmbedder("test-key", srv.URL, "jina-embeddings-v3", 4, srv.Client())
	vec, err := emb.EmbedQuery(context.Background(), "retry me")
	if err != nil {
		t.Fatalf("expected retry to succeed, got %v", err)
	}
	if len(vec) != 4 || attempts.Load() != 2 {
		t.Fatalf("unexpected retry result: len=%d attempts=%d", len(vec), attempts.Load())
	}

	// Dimension mismatch
	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"index": 0, "embedding": []float32{0.1, 0.2}},
			},
		})
	}))
	defer badSrv.Close()

	badEmb := NewJinaEmbedder("test-key", badSrv.URL, "jina-embeddings-v3", 4, badSrv.Client())
	if _, err := badEmb.EmbedQuery(context.Background(), "bad"); err == nil {
		t.Fatal("expected dimension mismatch error")
	}
}
