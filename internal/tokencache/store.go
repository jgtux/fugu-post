package tokencache

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Token is what the OAuth flow leaves on disk. It acts as the member on
// LinkedIn, so the file is 0600 inside a 0700 directory and never travels
// anywhere else.
type Token struct {
	AccessToken string    `json:"access_token"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// Valid reports whether the token can still be used, with a one-minute
// safety margin so calls started at the last second do not fail mid-flight.
func (t Token) Valid(now time.Time) bool {
	return t.AccessToken != "" && now.Before(t.ExpiresAt.Add(-time.Minute))
}

// Save writes the token, creating the parent directory with tight
// permissions. Chmod runs even when the file already exists, because
// WriteFile only applies its mode on creation.
func Save(path string, accessToken string, expiresAt time.Time) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("tokencache: creating directory: %w", err)
	}
	data, err := json.Marshal(Token{AccessToken: accessToken, ExpiresAt: expiresAt})
	if err != nil {
		return fmt.Errorf("tokencache: encoding token: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("tokencache: writing %s: %w", path, err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return fmt.Errorf("tokencache: tightening permissions on %s: %w", path, err)
	}
	return nil
}

// Load reads the cached token. A missing file is reported as os.ErrNotExist
// so callers can distinguish "never authorized" from "corrupted cache".
func Load(path string) (Token, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Token{}, fmt.Errorf("tokencache: no token at %s — run `fugupost auth`: %w", path, err)
		}
		return Token{}, fmt.Errorf("tokencache: reading %s: %w", path, err)
	}
	var t Token
	if err := json.Unmarshal(data, &t); err != nil {
		return Token{}, fmt.Errorf("tokencache: corrupted token file %s — remove it and run `fugupost auth`: %w", path, err)
	}
	return t, nil
}
