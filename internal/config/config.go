// Package config loads fugupost configuration from a TOML file with env
// overrides. Secrets live here or in the environment; the OAuth token lives
// separately in the token cache and never inside config.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// Config carries everything fugupost needs. ClientID and ClientSecret are
// required; the rest have workable defaults or get filled in by command
// output (person_urn comes from `fugupost userinfo`).
type Config struct {
	ClientID     string `toml:"client_id"`
	ClientSecret string `toml:"client_secret"`
	RedirectURI  string `toml:"redirect_uri"`
	PersonURN    string `toml:"person_urn"`
	Visibility   string `toml:"visibility"`
	TokenFile    string `toml:"token_file"`
}

const (
	// defaultRedirect must match a redirect URL registered in the LinkedIn
	// app exactly, or the authorization request is rejected.
	defaultRedirect = "http://localhost:1234/callback"

	defaultVisibility = "PUBLIC"
)

// DefaultPath is where the config file lives unless --config says otherwise.
func DefaultPath() string {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "fugupost", "config.toml")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "fugupost", "config.toml")
}

// DefaultTokenPath keeps the token under XDG data home, outside of config.
func DefaultTokenPath() string {
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, _ := os.UserHomeDir()
		data = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(data, "fugupost", "token.json")
}

// Load reads path (empty → DefaultPath) and applies env overrides on top.
// Env wins over file so secrets can rotate from the shell without touching
// anything on disk.
func Load(path string) (Config, error) {
	if path == "" {
		path = DefaultPath()
	}

	cfg := Config{}
	if _, err := os.Stat(path); err == nil {
		if _, err := toml.DecodeFile(path, &cfg); err != nil {
			return Config{}, fmt.Errorf("config: reading %s: %w", path, err)
		}
	}

	cfg.ClientID = getEnv("FUGUPOST_CLIENT_ID", cfg.ClientID)
	cfg.ClientSecret = getEnv("FUGUPOST_CLIENT_SECRET", cfg.ClientSecret)
	cfg.RedirectURI = getEnv("FUGUPOST_REDIRECT_URI", cfg.RedirectURI)
	cfg.PersonURN = getEnv("FUGUPOST_PERSON_URN", cfg.PersonURN)
	cfg.Visibility = getEnv("FUGUPOST_VISIBILITY", cfg.Visibility)
	cfg.TokenFile = getEnv("FUGUPOST_TOKEN_FILE", cfg.TokenFile)

	if cfg.RedirectURI == "" {
		cfg.RedirectURI = defaultRedirect
	}
	if cfg.Visibility == "" {
		cfg.Visibility = defaultVisibility
	}
	if cfg.TokenFile == "" {
		cfg.TokenFile = DefaultTokenPath()
	}

	var missing []string
	if cfg.ClientID == "" {
		missing = append(missing, "client_id")
	}
	if cfg.ClientSecret == "" {
		missing = append(missing, "client_secret")
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf(
			"config: missing %s — copy config.example.toml, fill it in at %s, or set the FUGUPOST_* env vars",
			strings.Join(missing, " and "), DefaultPath())
	}

	switch cfg.Visibility {
	case "PUBLIC", "CONNECTIONS":
	default:
		return Config{}, fmt.Errorf("config: visibility must be PUBLIC or CONNECTIONS, got %q", cfg.Visibility)
	}

	return cfg, nil
}

// getEnv returns the env value when set, otherwise the fallback. The fallback
// pattern keeps required-vs-optional explicit at the call site.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// errNoFile marks an absent config file so callers can decide whether env
// vars alone are enough.
var errNoFile = errors.New("config: file not found")
