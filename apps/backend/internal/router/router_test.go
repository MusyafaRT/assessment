package router

import (
	"testing"

	"assessment/backend/internal/config"
)

func TestNewRegistersAIGenerateRoute(t *testing.T) {
	cfg := &config.Config{
		Port:              "8080",
		Env:               "test",
		JWTSecret:         "test-secret",
		JinaBaseURL:       "https://api.jina.ai/v1/embeddings",
		JinaModel:         "jina-embeddings-v3",
		JinaDimensions:    512,
		RagChunkSize:      800,
		RagChunkOverlap:   120,
		OpenRouterBaseURL: "https://openrouter.ai/api/v1/chat/completions",
		OpenRouterModel:   "openai/gpt-4o-mini",
	}

	r := New(cfg, nil, nil)

	found := false
	for _, route := range r.Routes() {
		if route.Method == "POST" && route.Path == "/api/assessments/generate" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("POST /api/assessments/generate is not registered")
	}
}
