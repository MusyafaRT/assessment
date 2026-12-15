// Package ai menyediakan client untuk model bahasa (LLM) melalui OpenRouter.
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ErrNotConfigured dikembalikan ketika API key atau model belum diisi.
var ErrNotConfigured = errors.New("openrouter is not configured")

const (
	defaultBaseURL     = "https://openrouter.ai/api/v1/chat/completions"
	defaultHTTPTimeout = 90 * time.Second
	defaultMaxTokens   = 4096
	maxRetryAttempts   = 2
)

// Role pesan chat.
const (
	RoleSystem    = "system"
	RoleUser      = "user"
	RoleAssistant = "assistant"
)

// Message adalah satu pesan dalam percakapan chat.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// CompleteOptions mengatur parameter generasi.
type CompleteOptions struct {
	Temperature    float64
	MaxTokens      int
	ResponseFormat map[string]any
}

// Client adalah kontrak pemanggil model bahasa.
type Client interface {
	Model() string
	Complete(ctx context.Context, messages []Message, opts CompleteOptions) (string, error)
}

// OpenRouterClient memanggil OpenRouter Chat Completions API.
type OpenRouterClient struct {
	apiKey     string
	baseURL    string
	model      string
	siteURL    string
	appName    string
	maxTokens  int
	httpClient *http.Client
}

// NewOpenRouterClient membuat client baru. baseURL adalah endpoint lengkap
// (mis. https://openrouter.ai/api/v1/chat/completions).
func NewOpenRouterClient(apiKey, baseURL, model, siteURL, appName string, maxTokens int, httpClient *http.Client) *OpenRouterClient {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultHTTPTimeout}
	}
	if maxTokens <= 0 {
		maxTokens = defaultMaxTokens
	}
	return &OpenRouterClient{
		apiKey:     apiKey,
		baseURL:    baseURL,
		model:      model,
		siteURL:    siteURL,
		appName:    appName,
		maxTokens:  maxTokens,
		httpClient: httpClient,
	}
}

func (c *OpenRouterClient) Model() string {
	return c.model
}

type openRouterRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

type openRouterResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Code    any    `json:"code"`
	} `json:"error"`
}

// Complete mengirim percakapan dan mengembalikan konten jawaban model.
func (c *OpenRouterClient) Complete(ctx context.Context, messages []Message, opts CompleteOptions) (string, error) {
	if c.apiKey == "" || c.model == "" {
		return "", ErrNotConfigured
	}
	if len(messages) == 0 {
		return "", fmt.Errorf("messages tidak boleh kosong")
	}

	maxTokens := opts.MaxTokens
	if maxTokens <= 0 {
		maxTokens = c.maxTokens
	}
	payload, err := json.Marshal(openRouterRequest{
		Model:       c.model,
		Messages:    messages,
		Temperature: opts.Temperature,
		MaxTokens:   maxTokens,
	})
	if err != nil {
		return "", fmt.Errorf("marshal openrouter request: %w", err)
	}

	backoffs := []time.Duration{400 * time.Millisecond, 900 * time.Millisecond}
	var lastErr error

	for attempt := 0; attempt < maxRetryAttempts; attempt++ {
		if attempt > 0 {
			timer := time.NewTimer(backoffs[attempt-1])
			select {
			case <-ctx.Done():
				timer.Stop()
				return "", ctx.Err()
			case <-timer.C:
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewReader(payload))
		if err != nil {
			return "", fmt.Errorf("create openrouter request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		if c.siteURL != "" {
			req.Header.Set("HTTP-Referer", c.siteURL)
		}
		if c.appName != "" {
			req.Header.Set("X-Title", c.appName)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("call openrouter api: %w", err)
			continue
		}

		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		resp.Body.Close()
		if readErr != nil {
			lastErr = fmt.Errorf("read openrouter response: %w", readErr)
			continue
		}

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= http.StatusInternalServerError {
			lastErr = fmt.Errorf("openrouter temporary error (status %d): %s", resp.StatusCode, truncate(string(body), 500))
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("openrouter api error (status %d): %s", resp.StatusCode, truncate(string(body), 500))
		}

		var parsed openRouterResponse
		if err := json.Unmarshal(body, &parsed); err != nil {
			return "", fmt.Errorf("decode openrouter response: %w", err)
		}
		if parsed.Error != nil {
			return "", fmt.Errorf("openrouter api error: %s", parsed.Error.Message)
		}
		if len(parsed.Choices) == 0 {
			return "", fmt.Errorf("openrouter response has no choices")
		}

		content := strings.TrimSpace(parsed.Choices[0].Message.Content)
		if content == "" {
			return "", fmt.Errorf("openrouter response content is empty")
		}
		return content, nil
	}

	if lastErr == nil {
		lastErr = fmt.Errorf("openrouter request failed")
	}
	return "", lastErr
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}
