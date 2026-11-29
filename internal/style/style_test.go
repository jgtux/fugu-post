package style

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoad_SystemPromptHasVoiceAndRules(t *testing.T) {
	base := t.TempDir()
	write(t, base+"/rules.md", "R1: hook rule.")
	write(t, base+"/ban-list.md", "let's dive in")
	// Two corpus posts with different dates: the newest must come first.
	write(t, base+"/corpus/2026-01-01-old.md", "---\ndate: 2026-01-01\n---\n\nOLD VOICE TEXT.")
	write(t, base+"/corpus/2026-02-01-new.md", "---\ndate: 2026-02-01\n---\n\nNEW VOICE TEXT.")

	as, err := Load(base+"/rules.md", base+"/ban-list.md", base+"/corpus", 0)
	if err != nil {
		t.Fatal(err)
	}
	prompt := as.SystemPrompt()

	if !strings.Contains(prompt, "R1: hook rule.") {
		t.Error("rules layer missing from system prompt")
	}
	if !strings.Contains(prompt, "NEW VOICE TEXT.") || !strings.Contains(prompt, "OLD VOICE TEXT.") {
		t.Error("voice layer missing from system prompt")
	}
	if strings.Index(prompt, "NEW VOICE TEXT.") > strings.Index(prompt, "OLD VOICE TEXT.") {
		t.Error("voice examples are not ordered newest first")
	}
}

func TestLoad_MissingRulesIsFatal(t *testing.T) {
	base := t.TempDir()
	_, err := Load(base+"/rules.md", base+"/ban-list.md", base+"/corpus", 0)
	if err == nil {
		t.Error("missing rules file should be fatal for drafting")
	}
}

func TestLoad_MissingCorpusIsNotFatal(t *testing.T) {
	base := t.TempDir()
	write(t, base+"/rules.md", "R1.")
	as, err := Load(base+"/rules.md", base+"/ban-list.md", base+"/corpus", 0)
	if err != nil {
		t.Fatalf("voiceless drafting must work until the archive lands: %v", err)
	}
	if !strings.Contains(as.SystemPrompt(), "no corpus examples") {
		t.Error("voiceless mode should say so explicitly in the prompt")
	}
}

func TestViolations_CaseInsensitive(t *testing.T) {
	base := t.TempDir()
	write(t, base+"/rules.md", "R1.")
	write(t, base+"/ban-list.md", "let's dive in")
	as, err := Load(base+"/rules.md", base+"/ban-list.md", base+"/corpus", 0)
	if err != nil {
		t.Fatal(err)
	}

	if v := as.Violations("great post, LET'S DIVE IN!"); len(v) != 1 {
		t.Errorf("violations = %v, want the dive-in phrase", v)
	}
	if v := as.Violations("clean post"); len(v) != 0 {
		t.Errorf("clean post flagged: %v", v)
	}
}
