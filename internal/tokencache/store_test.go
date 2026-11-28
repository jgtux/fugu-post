package tokencache

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveLoad_Roundtrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "token.json")
	expires := time.Now().Add(60 * 24 * time.Hour).Truncate(time.Second)

	if err := Save(path, "tok-123", expires); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.AccessToken != "tok-123" {
		t.Errorf("access_token = %q, want tok-123", got.AccessToken)
	}
	if !got.ExpiresAt.Equal(expires) {
		t.Errorf("expires_at = %v, want %v", got.ExpiresAt, expires)
	}
}

// The token acts as the member on LinkedIn; a wider mode would let any local
// user read it, so the file mode is part of the contract, not a detail.
func TestSave_FileModeIs0600(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token.json")

	if err := Save(path, "tok", time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("Save: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("file mode = %o, want 600", perm)
	}
}

func TestLoad_MissingIsErrNotExist(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "token.json"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing token should wrap os.ErrNotExist, got: %v", err)
	}
}

func TestValid_RespectsMargin(t *testing.T) {
	now := time.Now()
	cases := map[string]struct {
		token Token
		want  bool
	}{
		"empty token":        {Token{}, false},
		"expires long ahead": {Token{AccessToken: "t", ExpiresAt: now.Add(time.Hour)}, true},
		"expired":            {Token{AccessToken: "t", ExpiresAt: now.Add(-time.Hour)}, false},
		// The one-minute margin means "expires in 30s" is already treated as dead.
		"expires inside margin": {Token{AccessToken: "t", ExpiresAt: now.Add(30 * time.Second)}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := tc.token.Valid(now); got != tc.want {
				t.Errorf("Valid() = %v, want %v", got, tc.want)
			}
		})
	}
}
