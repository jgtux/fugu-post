package compose

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jgtux/fugu-post/internal/llm"
	"github.com/jgtux/fugu-post/internal/store"
	"github.com/jgtux/fugu-post/internal/style"
)

// fakeGen is a deterministic generator: replies with the fixed output,
// recording the last system prompt it saw.
type fakeGen struct {
	output   string
	lastSys  string
	failOnce bool
}

func (f *fakeGen) Chat(_ context.Context, msgs []llm.Message) (string, error) {
	if f.failOnce {
		f.failOnce = false
		return "", errors.New("primary offline")
	}
	for _, m := range msgs {
		if m.Role == "system" {
			f.lastSys = m.Content
		}
	}
	return f.output, nil
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// testStyle builds a style.Assembler over temp files, with one corpus post
// so the voice layer is exercised too.
func testStyle(t *testing.T) style.Assembler {
	t.Helper()
	base := t.TempDir()
	writeTestFile(t, base+"/rules.md", "RULE-MECH-1: keep the hook under 140 characters.")
	writeTestFile(t, base+"/ban-list.md", "thrilled to announce\nlet's dive in")
	writeTestFile(t, base+"/corpus/2026-01-01-old-post.md",
		"---\ndate: 2026-01-01\n---\n\nOld corpus voice post.")

	as, err := style.Load(base+"/rules.md", base+"/ban-list.md", "", base+"/corpus", 0)
	if err != nil {
		t.Fatal(err)
	}
	return as
}

func TestNewDrafts_ParsesAndPersists(t *testing.T) {
	gen := &fakeGen{output: "First candidate hook.\n\nBody one.\n===CANDIDATE===\nSecond candidate hook.\n\nBody two."}
	st, err := store.Open(t.TempDir() + "/drafts.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	s := New(gen, st, testStyle(t), "test-model")
	ids, err := s.NewDrafts(context.Background(), "source article text", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 {
		t.Fatalf("ids = %d, want 2", len(ids))
	}
	d, _ := st.GetDraft(ids[0])
	if !strings.HasPrefix(d.Body, "First candidate hook.") {
		t.Errorf("first draft body = %q", d.Body)
	}
	if d.Model != "test-model" {
		t.Errorf("provenance model = %q", d.Model)
	}
	if !strings.Contains(gen.lastSys, "RULE-MECH-1") {
		t.Error("system prompt is missing the rules layer")
	}
	if !strings.Contains(gen.lastSys, "Old corpus voice post") {
		t.Error("system prompt is missing the voice layer")
	}
}

func TestNewDrafts_RejectsEmptySource(t *testing.T) {
	gen := &fakeGen{output: "x"}
	st, _ := store.Open(t.TempDir() + "/drafts.db")
	defer st.Close()

	s := New(gen, st, testStyle(t), "m")
	if _, err := s.NewDrafts(context.Background(), "   ", 1); err == nil {
		t.Error("empty source should error")
	}
}

func TestNewDrafts_GeneratorErrorPropagates(t *testing.T) {
	// The model-fallback logic lives in llm.Client (tested there); compose
	// must simply propagate generator failures without half-persisting drafts.
	gen := &fakeGen{output: "never used", failOnce: true}
	st, _ := store.Open(t.TempDir() + "/drafts.db")
	defer st.Close()

	s := New(gen, st, testStyle(t), "m")
	ids, err := s.NewDrafts(context.Background(), "source", 1)
	if err == nil {
		t.Fatal("generator failure should propagate")
	}
	if len(ids) != 0 {
		t.Errorf("no drafts should persist on failure, got %d", len(ids))
	}
}

func TestParseCandidates_TrimsAndDeduplicates(t *testing.T) {
	raw := "===CANDIDATE===\n  Same words, twice.  \n===CANDIDATE===\nsame words, TWICE.\n===CANDIDATE===\nDifferent one."
	got := parseCandidates(raw)
	if len(got) != 2 {
		t.Fatalf("candidates = %d, want 2 (case/whitespace duplicates collapse)", len(got))
	}
	if got[1] != "Different one." {
		t.Errorf("second candidate = %q", got[1])
	}
}

func TestParseCandidatesStripsHeading(t *testing.T) {
	raw := "**Candidato 1 — PT-BR**\n---\nPost body here.\n\n===CANDIDATE===\nSecond body."
	got := parseCandidates(raw)
	if len(got) != 2 {
		t.Fatalf("got %d candidates", len(got))
	}
	if got[0] != "Post body here." {
		t.Errorf("first candidate = %q", got[0])
	}
	if got[1] != "Second body." {
		t.Errorf("second candidate = %q", got[1])
	}
}
