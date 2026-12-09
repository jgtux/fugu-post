// Package article reads the blog's markdown articles: a small YAML-ish
// frontmatter block (title, description, og_image) followed by the body.
// It exists because the drafting prompt gets better context from structured
// fields than from a raw markdown dump, and because the cover image is
// needed when a draft is paired with one.
package article

import (
	"strings"
)

// Article is a parsed markdown article. Body is the text after the
// frontmatter; the frontmatter itself is not repeated there.
type Article struct {
	Title       string
	Description string
	OGImage     string
	Body        string
}

// Parse splits an optional leading "---" frontmatter block from the body and
// reads the fields fugupost uses. Values may be double-quoted or bare.
// A document without frontmatter is returned whole as Body.
func Parse(md string) Article {
	md = strings.TrimLeft(md, "\ufeff")
	a := Article{Body: md}

	rest, ok := strings.CutPrefix(md, "---")
	if !ok {
		return a
	}
	// CutPrefix leaves a leading newline; the block ends at the next line
	// that is exactly "---" (or "..."), which may carry trailing spaces.
	rest = strings.TrimLeft(rest, "\r\n")
	block, body, found := splitFrontmatter(rest)
	if !found {
		return a
	}
	a.Body = strings.TrimLeft(body, "\r\n")
	for _, line := range strings.Split(block, "\n") {
		key, val, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok {
			continue
		}
		val = strings.TrimSpace(val)
		val = strings.Trim(val, `"'`)
		switch strings.TrimSpace(key) {
		case "title":
			a.Title = val
		case "description":
			a.Description = val
		case "og_image":
			a.OGImage = val
		}
	}
	return a
}

// splitFrontmatter returns the block, the remainder, and whether the closing
// delimiter was found. Without the closing line the document is not treated
// as frontmatter: drafting the whole file is safer than dropping content.
func splitFrontmatter(s string) (block, body string, ok bool) {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if t := strings.TrimSpace(line); t == "---" || t == "..." {
			return strings.Join(lines[:i], "\n"),
				strings.Join(lines[i+1:], "\n"), true
		}
	}
	return "", s, false
}
