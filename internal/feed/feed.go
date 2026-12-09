// Package feed reads the blog's RSS feed so drafts can be generated from
// newly published articles without being told a file path. It is a thin
// RSS 2.0 reader: enough for the fields the drafting prompt needs, nothing
// more. Atom is out of scope until the blog emits it.
package feed

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// tagRE strips HTML from feed descriptions: Hakyll emits the article teaser
// with <figure>/<img> markup, which is noise inside a drafting prompt.
var tagRE = regexp.MustCompile(`<[^>]*>`)

// Article is one feed item, reduced to what the drafting prompt uses.
type Article struct {
	Title       string
	Link        string
	Description string
	GUID        string
	Published   time.Time
}

type rssDoc struct {
	Channel struct {
		Items []rssItem `xml:"item"`
	} `xml:"channel"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	GUID        string `xml:"guid"`
	PubDate     string `xml:"pubDate"`
}

// Parse reads an RSS 2.0 document. Items without a link are skipped: the
// link is the deduplication key, so an item without one cannot be tracked.
func Parse(r io.Reader) ([]Article, error) {
	var doc rssDoc
	if err := xml.NewDecoder(r).Decode(&doc); err != nil {
		return nil, fmt.Errorf("feed: parsing: %w", err)
	}
	out := make([]Article, 0, len(doc.Channel.Items))
	for _, it := range doc.Channel.Items {
		link := strings.TrimSpace(it.Link)
		if link == "" {
			continue
		}
		a := Article{
			Title:       strings.TrimSpace(it.Title),
			Link:        link,
			Description: cleanText(it.Description),
			GUID:        strings.TrimSpace(it.GUID),
		}
		if t, err := parseDate(it.PubDate); err == nil {
			a.Published = t
		}
		out = append(out, a)
	}
	return out, nil
}

// cleanText removes tags, unescapes entities and collapses whitespace so the
// description reads as a sentence, not as markup.
func cleanText(s string) string {
	s = tagRE.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.Join(strings.Fields(s), " ")
}

// Fetch downloads and parses a feed. The size limit keeps a hostile or
// broken server from streaming unbounded data into memory.
func Fetch(ctx context.Context, url string) ([]Article, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("feed: building request: %w", err)
	}
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("feed: fetching %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("feed: %s returned %s", url, resp.Status)
	}
	return Parse(io.LimitReader(resp.Body, 4<<20))
}

// parseDate accepts the date layouts found in RSS feeds, newest conventions
// first. An unparseable date is not an error: the article still drafts, it
// just cannot be ordered strictly by date.
func parseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	// Hakyll emits a two-letter "UT" zone; Go's MST layout needs three
	// letters, and UTC is the same thing.
	if strings.HasSuffix(s, " UT") {
		s = strings.TrimSuffix(s, " UT") + " UTC"
	}
	for _, layout := range []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		time.RFC3339,
		"Mon, 2 Jan 2006 15:04:05 -0700",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("feed: unrecognized date %q", s)
}
