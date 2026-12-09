// Package llm is a minimal OpenAI-compatible chat client (z.ai, Open WebUI,
// or anything with the same shape). It knows nothing about LinkedIn or
// drafts: chat in, text out.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Client posts chat completions to an OpenAI-compatible server. The fallback
// model exists because the primary Open WebUI model may be offline or
// rate-limited; a fallback keeps drafting available.
type Client struct {
	http     *http.Client
	baseURL  string
	apiKey   string
	model    string
	fallback string
	effort   string
}

// NewClient builds a client. effort selects the provider's reasoning depth
// (z.ai: low/high/max); empty leaves the provider default, which for
// always-thinking models can mean minutes per draft.
func NewClient(baseURL, apiKey, model, fallback, effort string) *Client {
	return &Client{
		http:     &http.Client{Timeout: 300 * time.Second},
		baseURL:  strings.TrimSuffix(baseURL, "/"),
		apiKey:   apiKey,
		model:    model,
		fallback: fallback,
		effort:   effort,
	}
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model           string    `json:"model"`
	Messages        []Message `json:"messages"`
	Temperature     float64   `json:"temperature"`
	ReasoningEffort string    `json:"reasoning_effort,omitempty"`
}

type chatResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Chat completes a conversation with the primary model, falling back to the
// configured fallback model if the primary attempt fails.
func (c *Client) Chat(ctx context.Context, messages []Message) (string, error) {
	out, err := c.chat(ctx, c.model, messages)
	if err == nil {
		return out, nil
	}
	if c.fallback == "" || c.fallback == c.model {
		return "", err
	}
	fallbackOut, fallbackErr := c.chat(ctx, c.fallback, messages)
	if fallbackErr != nil {
		return "", fmt.Errorf("llm: primary model %q failed (%v) and fallback %q also failed (%v)", c.model, err, c.fallback, fallbackErr)
	}
	return fallbackOut, nil
}

func (c *Client) chat(ctx context.Context, model string, messages []Message) (string, error) {
	body, err := json.Marshal(chatRequest{
		Model: model, Messages: messages, Temperature: 0.8,
		ReasoningEffort: c.effort,
	})
	if err != nil {
		return "", fmt.Errorf("llm: encoding request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("llm: building request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("llm: request to %s: %w", c.baseURL, err)
	}
	defer resp.Body.Close()

	var out chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("llm: decoding response (HTTP %d): %w", resp.StatusCode, err)
	}
	if resp.StatusCode >= 400 {
		msg := out.Error.Message
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return "", fmt.Errorf("llm: model %q rejected the request: %s", model, msg)
	}
	if len(out.Choices) == 0 || strings.TrimSpace(out.Choices[0].Message.Content) == "" {
		return "", fmt.Errorf("llm: model %q returned no content", model)
	}
	return strings.TrimSpace(out.Choices[0].Message.Content), nil
}
