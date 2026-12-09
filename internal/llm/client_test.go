package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The OpenAI-compatible chat endpoint is the whole contract with Open WebUI;
// these tests pin request shape and the fallback behavior.
func TestChat_Success(t *testing.T) {
	var gotModel, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		gotModel = req.Model
		w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"hello draft"}}]}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "sk-key", "primary", "", "")
	out, err := c.Chat(context.Background(), llmMessageOrDie(t))
	if err != nil {
		t.Fatal(err)
	}
	if out != "hello draft" {
		t.Errorf("out = %q", out)
	}
	if gotModel != "primary" {
		t.Errorf("model = %q", gotModel)
	}
	if gotAuth != "Bearer sk-key" {
		t.Errorf("authorization = %q", gotAuth)
	}
}

func TestChat_FallsBackOnPrimaryFailure(t *testing.T) {
	var models []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		models = append(models, req.Model)
		if req.Model == "primary" {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error":{"message":"model offline"}}`))
			return
		}
		w.Write([]byte(`{"choices":[{"message":{"content":"from fallback"}}]}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "k", "primary", "fallback", "")
	out, err := c.Chat(context.Background(), llmMessageOrDie(t))
	if err != nil {
		t.Fatal(err)
	}
	if out != "from fallback" {
		t.Errorf("out = %q", out)
	}
	if strings.Join(models, ",") != "primary,fallback" {
		t.Errorf("models tried = %v", models)
	}
}

func TestChat_BothModelsFailing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "k", "primary", "fallback", "")
	_, err := c.Chat(context.Background(), llmMessageOrDie(t))
	if err == nil || !strings.Contains(err.Error(), "fallback") {
		t.Errorf("error should name both models, got: %v", err)
	}
}

func llmMessageOrDie(t *testing.T) []Message {
	t.Helper()
	return []Message{{Role: "user", Content: "draft me a post"}}
}
