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

// LiteLLMClient memanggil LiteLLM Proxy OpenAI-compatible Chat Completions API.
type LiteLLMClient struct {
	apiKey     string
	baseURL    string
	model      string
	maxTokens  int
	httpClient *http.Client
}

// NewLiteLLMClient membuat client LiteLLM baru. baseURL adalah endpoint lengkap
// seperti http://localhost:4000/v1/chat/completions.
func NewLiteLLMClient(apiKey, baseURL, model string, maxTokens int, httpClient *http.Client) *LiteLLMClient {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 60 * time.Second}
	}
	if strings.TrimSpace(baseURL) == "" {
		baseURL = "http://localhost:4000/v1/chat/completions"
	}
	return &LiteLLMClient{
		apiKey:     strings.TrimSpace(apiKey),
		baseURL:    strings.TrimSpace(baseURL),
		model:      strings.TrimSpace(model),
		maxTokens:  maxTokens,
		httpClient: httpClient,
	}
}

// Model mengembalikan nama model yang dikonfigurasi.
func (c *LiteLLMClient) Model() string {
	return c.model
}

// Complete mengirim prompt ke LiteLLM dan mengembalikan teks balasan assistant.
func (c *LiteLLMClient) Complete(ctx context.Context, messages []Message, opts CompleteOptions) (string, error) {
	if c == nil || c.model == "" {
		return "", ErrNotConfigured
	}

	maxTokens := opts.MaxTokens
	if maxTokens <= 0 {
		maxTokens = c.maxTokens
	}

	responseFormat := opts.ResponseFormat
	if responseFormat == nil {
		responseFormat = map[string]any{"type": "json_object"}
	}

	reqBody := map[string]any{
		"model":           c.model,
		"messages":        messages,
		"temperature":     opts.Temperature,
		"response_format": responseFormat,
	}
	if maxTokens > 0 {
		reqBody["max_tokens"] = maxTokens
	}
	raw, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal litellm request: %w", err)
	}

	var lastErr error
	for attempt := range 3 {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(time.Duration(attempt) * 500 * time.Millisecond):
			}
		}

		content, retryable, err := c.doComplete(ctx, raw)
		if err == nil {
			return content, nil
		}
		lastErr = err
		if !retryable {
			return "", err
		}
	}
	return "", lastErr
}

func (c *LiteLLMClient) doComplete(ctx context.Context, raw []byte) (string, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewReader(raw))
	if err != nil {
		return "", false, fmt.Errorf("build litellm request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", !errors.Is(err, context.Canceled), fmt.Errorf("call litellm: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", true, fmt.Errorf("read litellm response: %w", err)
	}

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return "", true, fmt.Errorf("litellm temporary error (status %d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", false, fmt.Errorf("litellm error (status %d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", false, fmt.Errorf("decode litellm response: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return "", false, errors.New("litellm response has no choices")
	}
	content := strings.TrimSpace(parsed.Choices[0].Message.Content)
	if content == "" {
		return "", false, errors.New("litellm response content is empty")
	}
	return content, false, nil
}
