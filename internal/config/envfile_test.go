package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnvMapsStage0Names(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.env")
	content := "# comment\n" +
		`LINKEDIN_CLIENT_ID="abc123"` + "\n" +
		"LINKEDIN_CLIENT_SECRET='s3cret'\n" +
		"LINKEDIN_PERSON_URN=\n" +
		"IGNORED LINE\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FUGUPOST_ENV_FILE", path)
	for _, k := range []string{"FUGUPOST_CLIENT_ID", "FUGUPOST_CLIENT_SECRET", "FUGUPOST_PERSON_URN"} {
		t.Setenv(k, "")
	}

	got, err := LoadDotEnv()
	if err != nil {
		t.Fatal(err)
	}
	if got != path {
		t.Fatalf("loaded %q, want %q", got, path)
	}
	if v := os.Getenv("FUGUPOST_CLIENT_ID"); v != "abc123" {
		t.Errorf("client id = %q", v)
	}
	if v := os.Getenv("FUGUPOST_CLIENT_SECRET"); v != "s3cret" {
		t.Errorf("client secret = %q", v)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestLoadDotEnvDoesNotOverrideRealEnv(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.env")
	if err := os.WriteFile(path, []byte("FUGUPOST_CLIENT_ID=file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FUGUPOST_ENV_FILE", path)
	t.Setenv("FUGUPOST_CLIENT_ID", "shell")
	if _, err := LoadDotEnv(); err != nil {
		t.Fatal(err)
	}
	if v := os.Getenv("FUGUPOST_CLIENT_ID"); v != "shell" {
		t.Errorf("env override lost: %q", v)
	}
}

func TestLoadUsesDotEnvForClientID(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.env")
	if err := os.WriteFile(path, []byte("LINKEDIN_CLIENT_ID=from-env\nLINKEDIN_CLIENT_SECRET=sec\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FUGUPOST_ENV_FILE", path)
	t.Setenv("FUGUPOST_CLIENT_ID", "")
	t.Setenv("FUGUPOST_CLIENT_SECRET", "")
	cfg, err := Load(filepath.Join(dir, "missing.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ClientID != "from-env" || cfg.ClientSecret != "sec" {
		t.Fatalf("got %q/%q", cfg.ClientID, cfg.ClientSecret)
	}
}
