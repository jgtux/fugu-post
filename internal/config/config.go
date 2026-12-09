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

	// LLM drafting (Stage 2). Any OpenAI-compatible endpoint works: z.ai's
	// is https://api.z.ai/api/paas/v4, Open WebUI's is {host}/api. The
	// client appends "/chat/completions".
	LLMBaseURL  string `toml:"llm_base_url"`
	LLMAPIKey   string `toml:"llm_api_key"`
	LLMModel    string `toml:"llm_model"`
	LLMFallback string `toml:"llm_fallback_model"`
	// LLMReasoningEffort controls thinking depth (z.ai: low/high/max).
	// Empty uses the provider default, which on always-thinking models can
	// take minutes per draft.
	LLMReasoningEffort string `toml:"llm_reasoning_effort"`

	// Voice/mechanics data sources, relative to the working directory.
	CorpusDir   string `toml:"corpus_dir"`
	RulesFile   string `toml:"rules_file"`
	BanListFile string `toml:"ban_list_file"`
	DraftsDB    string `toml:"drafts_db"`

	// FeedURL is the blog RSS feed `draft new --from-rss` reads.
	FeedURL string `toml:"feed_url"`

	// WritingStyleFile is the author's writing-style skill (markdown). When
	// set, the Voice section and its published-writing rules are injected into
	// the drafting prompt; empty disables the layer.
	WritingStyleFile string `toml:"writing_style_file"`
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
	return filepath.Join(dataHome(), "fugupost", "token.json")
}

func dataHome() string {
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, _ := os.UserHomeDir()
		data = filepath.Join(home, ".local", "share")
	}
	return data
}

// Load reads path (empty → DefaultPath) and applies env overrides on top.
// Env wins over file so secrets can rotate from the shell without touching
// anything on disk.
func Load(path string) (Config, error) {
	if path == "" {
		path = DefaultPath()
	}
	if _, err := LoadDotEnv(); err != nil {
		return Config{}, err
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

	switch cfg.Visibility {
	case "PUBLIC", "CONNECTIONS":
	default:
		return Config{}, fmt.Errorf("config: visibility must be PUBLIC or CONNECTIONS, got %q", cfg.Visibility)
	}

	cfg.LLMBaseURL = getEnv("FUGUPOST_LLM_BASE_URL", cfg.LLMBaseURL)
	cfg.LLMAPIKey = getEnv("FUGUPOST_LLM_API_KEY", cfg.LLMAPIKey)
	cfg.LLMModel = getEnv("FUGUPOST_LLM_MODEL", cfg.LLMModel)
	cfg.LLMFallback = getEnv("FUGUPOST_LLM_FALLBACK_MODEL", cfg.LLMFallback)
	cfg.LLMReasoningEffort = getEnv("FUGUPOST_LLM_REASONING_EFFORT", cfg.LLMReasoningEffort)
	cfg.CorpusDir = getEnv("FUGUPOST_CORPUS_DIR", cfg.CorpusDir)
	cfg.RulesFile = getEnv("FUGUPOST_RULES_FILE", cfg.RulesFile)
	cfg.BanListFile = getEnv("FUGUPOST_BAN_LIST_FILE", cfg.BanListFile)
	cfg.DraftsDB = getEnv("FUGUPOST_DRAFTS_DB", cfg.DraftsDB)
	cfg.FeedURL = getEnv("FUGUPOST_FEED_URL", cfg.FeedURL)
	cfg.WritingStyleFile = getEnv("FUGUPOST_WRITING_STYLE_FILE", cfg.WritingStyleFile)

	if cfg.LLMBaseURL == "" {
		cfg.LLMBaseURL = "https://api.z.ai/api/paas/v4"
	}
	if cfg.LLMModel == "" {
		cfg.LLMModel = "glm-5.3-flash"
	}
	if cfg.CorpusDir == "" {
		cfg.CorpusDir = "corpus/posts"
	}
	if cfg.RulesFile == "" {
		cfg.RulesFile = "rules.md"
	}
	if cfg.BanListFile == "" {
		cfg.BanListFile = "prompts/ban-list.md"
	}
	if cfg.DraftsDB == "" {
		cfg.DraftsDB = filepath.Join(dataHome(), "fugupost", "drafts.db")
	}
	if cfg.FeedURL == "" {
		cfg.FeedURL = "https://fugu.cafe/rss.xml"
	}

	return cfg, nil
}

// ValidateLinkedIn checks the fields only the LinkedIn API path needs. It is
// separate from Load so drafting works before a LinkedIn app exists: `draft`
// must not require OAuth credentials it never uses.
func (c Config) ValidateLinkedIn() error {
	var missing []string
	if c.ClientID == "" {
		missing = append(missing, "client_id")
	}
	if c.ClientSecret == "" {
		missing = append(missing, "client_secret")
	}
	if len(missing) == 0 {
		return nil
	}
	return fmt.Errorf(
		"config: missing %s — set it in %s, in config.env (see config.example.env), or as FUGUPOST_* env vars",
		strings.Join(missing, " and "), DefaultPath())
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
