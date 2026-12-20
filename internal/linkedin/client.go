// Package linkedin is the only package that knows LinkedIn's endpoints,
// restli namespacing and OAuth surface. Everything else in fugupost stays
// API-agnostic; API drift is contained here.
package linkedin

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// APIBase is the versioned REST base for member content APIs.
const APIBase = "https://api.linkedin.com"

// restliVersion is required on every /v2 call by the restli contract.
const restliVersion = "2.0.0"

// ErrUnauthorized is wrapped by any 401 (via APIError.Unwrap) so callers can
// trigger the re-auth hint with errors.Is instead of string matching.
var ErrUnauthorized = errors.New("linkedin: unauthorized — run `fugupost auth` again")

// APIError carries the failing operation, HTTP status and response body.
// Error identity lives in Unwrap: 401 means the cached token is dead.
type APIError struct {
	Op     string
	Status int
	Body   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("linkedin: %s failed with HTTP %d: %s", e.Op, e.Status, e.Body)
}

func (e *APIError) Unwrap() error {
	if e.Status == http.StatusUnauthorized {
		return ErrUnauthorized
	}
	return nil
}

// TokenProvider supplies the current access token. A function, not a value:
// later stages can swap in a refresh-aware source without touching the client.
type TokenProvider func() (string, error)

// Client is the thin LinkedIn adapter. Constructor injection, no globals;
// main wires it.
type Client struct {
	http  *http.Client
	token TokenProvider
}

// defaultHTTPClient bounds every LinkedIn call so a hung API cannot hold
// the process (http.DefaultClient has no timeout).
var defaultHTTPClient = &http.Client{Timeout: 15 * time.Second}

func NewClient(token TokenProvider) *Client {
	return &Client{http: defaultHTTPClient, token: token}
}

// do performs an authenticated request. headers carries per-endpoint extras
// (restli version, content type) because the binary upload URL needs a
// different header set than the JSON APIs.
func (c *Client) do(ctx context.Context, op, method, url string, headers map[string]string, body []byte) (*http.Response, error) {
	tok, err := c.token()
	if err != nil {
		return nil, fmt.Errorf("linkedin: %s: loading token: %w", op, err)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("linkedin: %s: building request: %w", op, err)
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("linkedin: %s: request: %w", op, err)
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
		return nil, &APIError{Op: op, Status: resp.StatusCode, Body: string(b)}
	}
	return resp, nil
}
