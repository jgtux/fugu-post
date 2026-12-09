package cli

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/jgtux/fugu-post/internal/og"
)

var urlRE = regexp.MustCompile(`https?://[^\s<>"]+`)

// linkInText returns the first URL in a post body, without trailing
// punctuation that reads as sentence punctuation rather than part of the URL.
func linkInText(body string) string {
	m := urlRE.FindString(body)
	return strings.TrimRight(m, ".,;:!?)")
}

// prepareLink fetches the Open Graph card for a URL and, when the page has an
// image, downloads it so the upload path can attach a thumbnail LinkedIn
// accepts (og:image is webp on fugu.cafe). The cleanup is always callable.
func prepareLink(ctx context.Context, pageURL string) (og.Card, og.Image, string, func()) {
	cleanup := func() {}
	card, html, err := og.FetchPage(ctx, pageURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: link preview unavailable (%v)\n", err)
		return og.Card{}, og.Image{}, "", cleanup
	}
	img := og.BestImage(pageURL, html, card.Image)
	if img.URL == "" {
		return card, img, "", cleanup
	}
	path, err := og.DownloadImage(ctx, img.URL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: card image not downloaded (%v)\n", err)
		return card, img, "", cleanup
	}
	return card, img, path, func() { os.Remove(path) }
}

// resolveImage turns a --image spec into a local file ready for upload. The
// spec is a URL, a local path, or the candidate index printed by
// `draft preview` (indexes refer to the article's images, in document order).
func resolveImage(ctx context.Context, spec, pageURL string) (og.Image, string, func(), error) {
	spec = strings.TrimSpace(spec)
	if n, err := strconv.Atoi(spec); err == nil {
		if pageURL == "" {
			return og.Image{}, "", func() {}, fmt.Errorf("--image %d needs a link in the post body", n)
		}
		_, html, err := og.FetchPage(ctx, pageURL)
		if err != nil {
			return og.Image{}, "", func() {}, err
		}
		imgs := og.Images(pageURL, html)
		if n < 0 || n >= len(imgs) {
			return og.Image{}, "", func() {}, fmt.Errorf("--image %d: article has %d images (0-%d)", n, len(imgs), len(imgs)-1)
		}
		spec = imgs[n].URL
	}

	if strings.HasPrefix(spec, "http://") || strings.HasPrefix(spec, "https://") {
		path, err := og.DownloadImage(ctx, spec)
		if err != nil {
			return og.Image{URL: spec}, "", func() {}, err
		}
		return og.Image{URL: spec}, path, func() { os.Remove(path) }, nil
	}
	if _, err := os.Stat(spec); err != nil {
		return og.Image{URL: spec}, "", func() {}, fmt.Errorf("--image %s: %w", spec, err)
	}
	return og.Image{URL: spec}, spec, func() {}, nil
}
