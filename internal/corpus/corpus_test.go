package corpus

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Sample in the shape LinkedIn's larger archive produces: BOM, renamed-ish
// headers, quoted multi-line commentary, and a reshare without commentary.
func sampleCSV(bom bool) string {
	s := "Date,Link,Visibility,Commentary,Shared URL,Media URL\n" +
		"2026-01-15 08:30:00,https://www.linkedin.com/feed/update/1,PUBLIC,\"First post\n" +
		"with a second line\",,https://cdn.linkedin.com/img1.png\n" +
		"2026-02-01 10:00:00,https://www.linkedin.com/feed/update/2,CONNECTIONS,\"OpenBSD httpd notes: https://example\",https://fugu.cafe/article,,\n" +
		"2026-02-03 09:00:00,https://www.linkedin.com/feed/update/3,PUBLIC,,,https://cdn.linkedin.com/img2.png\n"
	if bom {
		s = "\uFEFF" + s
	}
	return s
}

func TestParseSharesCSV_ParsesBOMAndMultiline(t *testing.T) {
	posts, skipped, err := ParseSharesCSV(strings.NewReader(sampleCSV(true)))
	if err != nil {
		t.Fatalf("ParseSharesCSV: %v", err)
	}
	if len(posts) != 2 {
		t.Fatalf("posts = %d, want 2 (reshare without commentary is skipped)", len(posts))
	}
	if skipped != 1 {
		t.Errorf("skipped = %d, want 1", skipped)
	}
	first := posts[0]
	if !strings.Contains(first.Text, "second line") {
		t.Errorf("multi-line commentary lost: %q", first.Text)
	}
	if want := time.Date(2026, 1, 15, 8, 30, 0, 0, time.UTC); !first.Date.Equal(want) {
		t.Errorf("date = %v, want %v", first.Date, want)
	}
	if first.MediaURL == "" {
		t.Error("first post should carry the media URL")
	}
	second := posts[1]
	if second.SharedURL == "" || second.MediaURL != "" {
		t.Errorf("second post should be a link share, got %+v", second)
	}
}

func TestParseSharesCSV_EmptyCommentaryColumnIsError(t *testing.T) {
	_, _, err := ParseSharesCSV(strings.NewReader("Date,Link\n2026-01-01,x\n"))
	if err == nil || !strings.Contains(err.Error(), "commentary") {
		t.Errorf("expected a named-header error, got: %v", err)
	}
}

func TestWriteCorpus_OneFilePerUniquePost(t *testing.T) {
	posts, _, err := ParseSharesCSV(strings.NewReader(sampleCSV(false)))
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	written, err := WriteCorpus(posts, out)
	if err != nil {
		t.Fatalf("WriteCorpus: %v", err)
	}
	if written != len(posts) {
		t.Errorf("written = %d, want %d", written, len(posts))
	}

	// The undated reshare-free first file must carry the original text
	// verbatim: the corpus is the voice reference, untouched.
	matches, _ := filepath.Glob(filepath.Join(out, "*.md"))
	if len(matches) != len(posts) {
		t.Errorf("files = %d, want %d", len(matches), len(posts))
	}
	found := false
	for _, f := range matches {
		b, _ := os.ReadFile(f)
		if strings.Contains(string(b), "second line") {
			found = true
			if !strings.Contains(string(b), "type: image") {
				t.Errorf("image post misclassified in %s", f)
			}
		}
	}
	if !found {
		t.Error("multi-line post text not found in any corpus file")
	}
}

func TestWriteCorpus_DeduplicatesSameText(t *testing.T) {
	posts := []Post{
		{Date: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Text: "Same text here"},
		{Date: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC), Text: "same   TEXT\nhere"},
	}
	out := t.TempDir()
	written, err := WriteCorpus(posts, out)
	if err != nil {
		t.Fatal(err)
	}
	if written != 1 {
		t.Errorf("written = %d, want 1 (same text, different dates, is a duplicate)", written)
	}
}

func TestSlug_SafeAndShort(t *testing.T) {
	got := slug("OpenBSD: httpd & relayd — um setup com acentuação!")
	if strings.ContainsAny(got, " :&—á") {
		t.Errorf("slug contains unsafe characters: %q", got)
	}
	if len(got) > 41 {
		t.Errorf("slug too long: %q", got)
	}
}
