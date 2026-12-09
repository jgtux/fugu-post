package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// envAliases maps the Stage 0 shell names in config.env to the FUGUPOST_*
// names Load understands. config.env predates the Go binary; keeping the
// mapping means one file feeds both the probe scripts and the CLI.
var envAliases = map[string]string{
	"LINKEDIN_CLIENT_ID":     "FUGUPOST_CLIENT_ID",
	"LINKEDIN_CLIENT_SECRET": "FUGUPOST_CLIENT_SECRET",
	"LINKEDIN_REDIRECT_URI":  "FUGUPOST_REDIRECT_URI",
	"LINKEDIN_PERSON_URN":    "FUGUPOST_PERSON_URN",
	"LINKEDIN_VISIBILITY":    "FUGUPOST_VISIBILITY",
}

// LoadDotEnv reads KEY=VALUE pairs from the first existing file among
// $FUGUPOST_ENV_FILE, ./config.env and <config dir>/fugupost/config.env.
// Variables already present in the environment win, so exporting a value
// still overrides the file. It returns the path loaded, or "" when none
// exists; a missing file is not an error unless FUGUPOST_ENV_FILE named it.
func LoadDotEnv() (string, error) {
	var candidates []string
	if p := os.Getenv("FUGUPOST_ENV_FILE"); p != "" {
		candidates = []string{p}
	} else {
		candidates = []string{"config.env", filepath.Join(filepath.Dir(DefaultPath()), "config.env")}
	}

	for _, path := range candidates {
		f, err := os.Open(path)
		if err != nil {
			if os.IsNotExist(err) && path != os.Getenv("FUGUPOST_ENV_FILE") {
				continue
			}
			return "", fmt.Errorf("config: reading env file %s: %w", path, err)
		}
		err = parseEnv(f)
		f.Close()
		if err != nil {
			return "", fmt.Errorf("config: %s: %w", path, err)
		}
		return path, nil
	}
	return "", nil
}

func parseEnv(f *os.File) error {
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue // not an assignment; config.env is human-edited
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		val = strings.Trim(val, `"'`)
		if key == "" {
			continue
		}
		if alias, ok := envAliases[key]; ok {
			key = alias
		}
		if os.Getenv(key) != "" {
			continue
		}
		if err := os.Setenv(key, val); err != nil {
			return err
		}
	}
	return sc.Err()
}
