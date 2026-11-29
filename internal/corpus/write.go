package corpus

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// WriteCorpus writes one markdown file per post into outDir. Duplicate text
// (same content, collapsed whitespace) is written once: the corpus is a
// voice reference, and repeats add no information. Returns the number of
// files written.
func WriteCorpus(posts []Post, outDir string) (int, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return 0, fmt.Errorf("corpus: creating %s: %w", outDir, err)
	}

	seen := make(map[string]bool, len(posts))
	used := make(map[string]bool, len(posts))
	written := 0
	for _, p := range posts {
		key := collapse(p.Text)
		if seen[key] {
			continue
		}
		seen[key] = true

		name := fileName(p, used)
		full := filepath.Join(outDir, name)
		if err := os.WriteFile(full, []byte(markdown(p)), 0o644); err != nil {
			return written, fmt.Errorf("corpus: writing %s: %w", full, err)
		}
		written++
	}
	return written, nil
}

func collapse(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

func markdown(p Post) string {
	var b strings.Builder
	b.WriteString("---\n")
	if !p.Date.IsZero() {
		b.WriteString("date: " + p.Date.Format("2006-01-02") + "\n")
	}
	b.WriteString("type: " + postType(p) + "\n")
	if p.Visibility != "" {
		b.WriteString("visibility: " + p.Visibility + "\n")
	}
	if p.Link != "" {
		b.WriteString("link: " + p.Link + "\n")
	}
	if p.SharedURL != "" {
		b.WriteString("shared_url: " + p.SharedURL + "\n")
	}
	if p.MediaURL != "" {
		b.WriteString("media_url: " + p.MediaURL + "\n")
	}
	b.WriteString("---\n\n")
	b.WriteString(p.Text)
	b.WriteString("\n")
	return b.String()
}

// postType classifies by what the row references: an attached media asset is
// an image share, a shared URL is a link share, plain text is text.
func postType(p Post) string {
	switch {
	case p.MediaURL != "":
		return "image"
	case p.SharedURL != "":
		return "link"
	default:
		return "text"
	}
}

func slug(text string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(text) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
		if b.Len() >= 40 {
			break
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		s = "post"
	}
	return s
}

// fileName builds "<date>-<slug>.md", de-duplicating slugs with a counter.
// Undated posts sort under "undated" so they never collide with dated ones.
func fileName(p Post, used map[string]bool) string {
	day := "undated"
	if !p.Date.IsZero() {
		day = p.Date.Format("2006-01-02")
	}
	base := day + "-" + slug(p.Text)
	name := base + ".md"
	for i := 2; used[name]; i++ {
		name = fmt.Sprintf("%s-%d.md", base, i)
	}
	used[name] = true
	return name
}
