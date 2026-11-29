// Package corpus turns LinkedIn's own data export (Shares.csv) into the
// voice corpus: one markdown file per post, original text untouched — the
// text is the voice reference, so no cleaning, rewriting or trimming here.
package corpus

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
	"time"
)

// Post is one entry from the export, normalized.
type Post struct {
	Date       time.Time
	Link       string
	Text       string
	SharedURL  string
	MediaURL   string
	Visibility string
}

// fieldAliases maps export fields to accepted headers. LinkedIn has renamed
// these columns over the years, so matching is done on a normalized form
// (lowercase, alphanumerics only) against known aliases.
var fieldAliases = map[string][]string{
	"date":       {"date"},
	"link":       {"link", "sharelink", "postlink"},
	"text":       {"commentary", "sharecommentary", "sharecommentarytext", "text", "post"},
	"sharedurl":  {"sharedurl", "sharedlink", "url", "articleurl"},
	"mediaurl":   {"mediaurl", "media", "mediaassets"},
	"visibility": {"visibility", "audience"},
}

// normalizeHeader keeps alphanumerics only, so "Share Commentary",
// "shareCommentary" and "share_commentary" all match.
func normalizeHeader(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func mapHeaders(header []string) map[string]int {
	cols := make(map[string]int, len(fieldAliases))
	for field, aliases := range fieldAliases {
		cols[field] = -1
		for i, h := range header {
			n := normalizeHeader(h)
			for _, alias := range aliases {
				if n == alias {
					cols[field] = i
					break
				}
			}
			if cols[field] != -1 {
				break
			}
		}
	}
	return cols
}

func pick(cols map[string]int, field string, row []string) string {
	i := cols[field]
	if i < 0 || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

var dateLayouts = []string{
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05Z",
	"2006-01-02T15:04:05",
	"2006-01-02",
	"02/01/2006",
}

func parseDate(s string) (time.Time, error) {
	for _, layout := range dateLayouts {
		t, err := time.Parse(layout, s)
		if err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unknown date format %q", s)
}

// ParseSharesCSV parses Shares.csv from the larger LinkedIn data archive.
// A UTF-8 BOM is tolerated, quoted multi-line commentary is handled by the
// CSV reader, and rows without commentary (pure reshares) are skipped —
// they carry no voice and are counted separately.
func ParseSharesCSV(r io.Reader) (posts []Post, skipped int, err error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1 // columns were renamed/added across export versions

	rows, err := cr.ReadAll()
	if err != nil {
		return nil, 0, fmt.Errorf("corpus: reading csv: %w", err)
	}
	if len(rows) == 0 {
		return nil, 0, fmt.Errorf("corpus: csv is empty")
	}

	header := rows[0]
	// LinkedIn exports start with a UTF-8 BOM; strip it from the first cell.
	header[0] = strings.TrimPrefix(header[0], "\uFEFF")
	cols := mapHeaders(header)
	if cols["text"] == -1 {
		return nil, 0, fmt.Errorf("corpus: no commentary/text column found — headers seen: %v", header)
	}

	for _, row := range rows[1:] {
		text := strings.TrimSpace(pick(cols, "text", row))
		if text == "" {
			skipped++
			continue
		}
		p := Post{
			Link:       pick(cols, "link", row),
			Text:       text,
			SharedURL:  pick(cols, "sharedurl", row),
			MediaURL:   pick(cols, "mediaurl", row),
			Visibility: pick(cols, "visibility", row),
		}
		if d := pick(cols, "date", row); d != "" {
			t, err := parseDate(d)
			if err != nil {
				return nil, skipped, fmt.Errorf("corpus: row with %q: %w", d, err)
			}
			p.Date = t
		}
		posts = append(posts, p)
	}
	return posts, skipped, nil
}
