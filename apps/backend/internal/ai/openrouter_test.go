package ai

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestOpenRouterNotConfigured(t *testing.T) {
	client := NewOpenRouterClient("", "", "", "", "", 0, nil)
	if _, err := client.Complete(context.Background(), []Message{{Role: RoleUser, Content: "hi"}}, CompleteOptions{}); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("expected ErrNotConfigured, got %v", err)
	}
}

func TestOpenRouterComplete(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected Authorization header: %q", got)
		}
		if got := r.Header.Get("HTTP-Referer"); got != "https://example.test" {
			t.Fatalf("unexpected HTTP-Referer header: %q", got)
		}
		if got := r.Header.Get("X-Title"); got != "assessment-test" {
			t.Fatalf("unexpected X-Title header: %q", got)
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"  hello world  "}}]}`))
	}))
	defer srv.Close()

	client := NewOpenRouterClient("test-key", srv.URL, "openai/gpt-4o-mini", "https://example.test", "assessment-test", 256, srv.Client())
	got, err := client.Complete(context.Background(), []Message{{Role: RoleUser, Content: "hi"}}, CompleteOptions{})
	if err != nil {
		t.Fatalf("Complete failed: %v", err)
	}
	if got != "hello world" {
		t.Fatalf("unexpected content: %q", got)
	}
}

func TestOpenRouterRetriesTemporaryError(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"message":"rate limited"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer srv.Close()

	client := NewOpenRouterClient("test-key", srv.URL, "model", "", "", 0, srv.Client())
	got, err := client.Complete(context.Background(), []Message{{Role: RoleUser, Content: "hi"}}, CompleteOptions{})
	if err != nil {
		t.Fatalf("expected retry to succeed, got %v", err)
	}
	if got != "ok" || attempts.Load() != 2 {
		t.Fatalf("unexpected result: content=%q attempts=%d", got, attempts.Load())
	}
}

func TestOpenRouterAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"invalid key"}}`))
	}))
	defer srv.Close()

	client := NewOpenRouterClient("bad-key", srv.URL, "model", "", "", 0, srv.Client())
	if _, err := client.Complete(context.Background(), []Message{{Role: RoleUser, Content: "hi"}}, CompleteOptions{}); err == nil {
		t.Fatal("expected API error")
	}
}
