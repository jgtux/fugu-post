// Package og reads Open Graph metadata from a page. LinkedIn builds a link
// card from these tags when a post carries an article URL, so publishing a
// draft with a link means fetching them first.
package og

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"strings"
	"time"
)

// Card is what LinkedIn will show for a shared link.
type Card struct {
	URL         string
	Title       string
	Description string
	Image       string
}

var (
	metaRE  = regexp.MustCompile(`(?is)<meta\s[^>]*>`)
	attrRE  = regexp.MustCompile(`(?is)([\w:-]+)\s*=\s*("([^"]*)"|'([^']*)')`)
	titleRE = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
)

// Parse extracts og:title, og:description and og:image (with twitter: and
// <title>/<meta name=description> as fallbacks). It never fails: a page
// without metadata yields a Card with only URL filled in.
func Parse(pageURL, body string) Card {
	c := Card{URL: pageURL}
	meta := make(map[string]string)
	for _, tag := range metaRE.FindAllString(body, -1) {
		attrs := make(map[string]string)
		for _, m := range attrRE.FindAllStringSubmatch(tag, -1) {
			key := strings.ToLower(m[1])
			val := m[3]
			if val == "" {
				val = m[4]
			}
			attrs[key] = html.UnescapeString(strings.TrimSpace(val))
		}
		key := attrs["property"]
		if key == "" {
			key = attrs["name"]
		}
		if key == "" || attrs["content"] == "" {
			continue
		}
		key = strings.ToLower(key)
		if _, seen := meta[key]; !seen {
			meta[key] = attrs["content"]
		}
	}

	c.Title = firstNonEmpty(meta["og:title"], meta["twitter:title"])
	if c.Title == "" {
		if m := titleRE.FindStringSubmatch(body); m != nil {
			c.Title = html.UnescapeString(strings.TrimSpace(m[1]))
		}
	}
	c.Description = firstNonEmpty(meta["og:description"], meta["twitter:description"], meta["description"])
	c.Image = firstNonEmpty(meta["og:image"], meta["twitter:image"])
	if c.Image != "" {
		if abs, err := resolve(pageURL, c.Image); err == nil {
			c.Image = abs
		}
	}
	return c
}

// Fetch downloads a page and parses its card.
func Fetch(ctx context.Context, pageURL string) (Card, error) {
	card, _, err := FetchPage(ctx, pageURL)
	return card, err
}

// FetchPage returns the card and the raw HTML, which BestImage needs to look
// at the article's own pictures.
func FetchPage(ctx context.Context, pageURL string) (Card, string, error) {
	body, err := get(ctx, pageURL, 2<<20)
	if err != nil {
		return Card{}, "", err
	}
	return Parse(pageURL, string(body)), string(body), nil
}

// DownloadImage saves the card image to a temp file and returns its path; the
// caller removes it. The extension follows the URL, but the upload path sniffs
// magic bytes, so a webp og:image is transcoded to png anyway.
func DownloadImage(ctx context.Context, imageURL string) (string, error) {
	body, err := get(ctx, imageURL, 8<<20)
	if err != nil {
		return "", err
	}
	ext := path.Ext(imageURL)
	if ext == "" || len(ext) > 6 {
		ext = ".img"
	}
	f, err := os.CreateTemp("", "fugupost-og-*"+ext)
	if err != nil {
		return "", err
	}
	if _, err := f.Write(body); err != nil {
		f.Close()
		os.Remove(f.Name())
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// httpClient bounds the OG image fetch (the per-call context already has a
// 10 s deadline; the client timeout is the second belt).
var httpClient = &http.Client{Timeout: 15 * time.Second}

func get(ctx context.Context, rawURL string, limit int64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "fugupost/0.1 (+https://fugu.cafe)")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("og: %s returned %s", rawURL, resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("og: %s: corpo maior que %d bytes", rawURL, limit)
	}
	return b, nil
}

func resolve(base, ref string) (string, error) {
	b, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	r, err := url.Parse(ref)
	if err != nil {
		return "", err
	}
	return b.ResolveReference(r).String(), nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
