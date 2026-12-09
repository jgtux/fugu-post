package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad_EnvOverridesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	file := `
client_id = "file-id"
client_secret = "file-secret"
person_urn = "urn:li:person:file"
`
	if err := os.WriteFile(path, []byte(file), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("FUGUPOST_CLIENT_ID", "env-id")
	t.Setenv("FUGUPOST_REDIRECT_URI", "http://localhost:9999/callback")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.ClientID != "env-id" {
		t.Errorf("client_id = %q, want env-id (env wins over file)", cfg.ClientID)
	}
	if cfg.ClientSecret != "file-secret" {
		t.Errorf("client_secret = %q, want file-secret", cfg.ClientSecret)
	}
	if cfg.RedirectURI != "http://localhost:9999/callback" {
		t.Errorf("redirect_uri = %q, want env value", cfg.RedirectURI)
	}
	if cfg.PersonURN != "urn:li:person:file" {
		t.Errorf("person_urn = %q, want file value", cfg.PersonURN)
	}
}

func TestLoad_DoesNotRequireLinkedInCreds(t *testing.T) {
	// Drafting must work before a LinkedIn app exists; only the LinkedIn
	// commands validate these fields.
	t.Setenv("FUGUPOST_CLIENT_ID", "")
	t.Setenv("FUGUPOST_CLIENT_SECRET", "")

	path := filepath.Join(t.TempDir(), "missing.toml")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load should succeed without client_id/client_secret: %v", err)
	}
	if cfg.LLMModel != "glm-5.3-flash" {
		t.Errorf("default model = %q", cfg.LLMModel)
	}
	if cfg.FeedURL != "https://fugu.cafe/rss.xml" {
		t.Errorf("default feed_url = %q", cfg.FeedURL)
	}

	err = cfg.ValidateLinkedIn()
	if err == nil {
		t.Fatal("ValidateLinkedIn should fail without client_id/client_secret")
	}
	if !strings.Contains(err.Error(), "client_id") || !strings.Contains(err.Error(), "client_secret") {
		t.Errorf("error should name the missing fields, got: %v", err)
	}
	if !strings.Contains(err.Error(), "config.env") {
		t.Errorf("error should hint at the fix, got: %v", err)
	}
}

func TestLoad_DefaultsApplied(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte(""), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FUGUPOST_CLIENT_ID", "id")
	t.Setenv("FUGUPOST_CLIENT_SECRET", "secret")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.RedirectURI != defaultRedirect {
		t.Errorf("redirect_uri = %q, want %q", cfg.RedirectURI, defaultRedirect)
	}
	if cfg.Visibility != defaultVisibility {
		t.Errorf("visibility = %q, want %q", cfg.Visibility, defaultVisibility)
	}
	if cfg.TokenFile == "" {
		t.Error("token_file should default to the XDG data path, got empty")
	}
}

func TestLoad_RejectsBadVisibility(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	file := `
client_id = "id"
client_secret = "secret"
visibility = "FRIENDS"
`
	if err := os.WriteFile(path, []byte(file), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "PUBLIC or CONNECTIONS") {
		t.Errorf("Load should reject unknown visibility, got: %v", err)
	}
}
