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

	as, err := Load(base+"/rules.md", base+"/ban-list.md", "", base+"/corpus", 0)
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
	_, err := Load(base+"/rules.md", base+"/ban-list.md", "", base+"/corpus", 0)
	if err == nil {
		t.Error("missing rules file should be fatal for drafting")
	}
}

func TestLoad_MissingCorpusIsNotFatal(t *testing.T) {
	base := t.TempDir()
	write(t, base+"/rules.md", "R1.")
	as, err := Load(base+"/rules.md", base+"/ban-list.md", "", base+"/corpus", 0)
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
	as, err := Load(base+"/rules.md", base+"/ban-list.md", "", base+"/corpus", 0)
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

func TestVoiceSubsetKeepsVoiceOnly(t *testing.T) {
	md := "# Style\n\n## Shape\n\nArticle sections.\n\n## Voice\n\n- No em dashes.\n\n## Rules for published writing\n\n- Numbers from code that ran.\n"
	got := voiceSubset(md)
	if strings.Contains(got, "Article sections") {
		t.Errorf("article shape leaked into voice subset: %q", got)
	}
	if !strings.Contains(got, "No em dashes") || !strings.Contains(got, "Numbers from code") {
		t.Errorf("voice or rules missing: %q", got)
	}
}

func TestLoadIncludesWritingStyle(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("rules.md", "1. rule")
	write("ban-list.md", "synergy")
	write("style.md", "## Shape\n\nArticle sections.\n\n## Voice\n\nNo em dashes.\n")
	if err := os.Mkdir(filepath.Join(dir, "corpus"), 0o755); err != nil {
		t.Fatal(err)
	}
	as, err := Load(filepath.Join(dir, "rules.md"), filepath.Join(dir, "ban-list.md"), filepath.Join(dir, "style.md"), filepath.Join(dir, "corpus"), 0)
	if err != nil {
		t.Fatal(err)
	}
	p := as.SystemPrompt()
	if !strings.Contains(p, "AUTHOR STYLE") || !strings.Contains(p, "No em dashes") {
		t.Fatalf("style layer missing:\n%s", p)
	}
	if strings.Contains(p, "Article sections") {
		t.Errorf("article shape leaked into prompt")
	}
}
