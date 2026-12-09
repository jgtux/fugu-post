package og

import (
	"regexp"
	"strconv"
	"strings"
)

// Image is a candidate picture found in a page's body.
type Image struct {
	URL      string
	Alt      string
	Width    int
	Height   int
	InFigure bool
	Theme    string // "light"/"dark" when the site ships both variants
	Badge    bool   // site footer badges, icons and other furniture
}

var (
	imgRE   = regexp.MustCompile(`(?is)<img\s[^>]*>`)
	figOpen = regexp.MustCompile(`(?is)<figure[\s>]`)
	figEnd  = regexp.MustCompile(`(?is)</figure>`)
)

// Images lists the images in body in document order, resolving relative srcs
// against pageURL and marking the ones that are obviously not content.
func Images(pageURL, body string) []Image {
	figures := figureRanges(body)
	var out []Image
	for _, tag := range imgRE.FindAllStringIndex(body, -1) {
		attrs := attrsOf(body[tag[0]:tag[1]])
		src := attrs["src"]
		if src == "" || strings.HasPrefix(src, "data:") {
			continue
		}
		if abs, err := resolve(pageURL, src); err == nil {
			src = abs
		}
		width, _ := strconv.Atoi(attrs["width"])
		height, _ := strconv.Atoi(attrs["height"])
		out = append(out, Image{
			URL:      src,
			Alt:      attrs["alt"],
			Width:    width,
			Height:   height,
			InFigure: inRanges(figures, tag[0]),
			Theme:    themeOf(attrs["class"]),
			Badge:    isBadge(src, width, height),
		})
	}
	return out
}

// BestImage picks the picture to use as the link-card thumbnail. Articles are
// authored with the lead image first, so the first usable raster image is the
// intended cover; charts (svg) and footer badges are skipped, as are the dark
// duplicates of light/dark figure pairs. og:image is the fallback.
func BestImage(pageURL, body, ogImage string) Image {
	for _, img := range Images(pageURL, body) {
		if usable(img) {
			return img
		}
	}
	if ogImage != "" {
		if abs, err := resolve(pageURL, ogImage); err == nil {
			ogImage = abs
		}
		return Image{URL: ogImage}
	}
	return Image{}
}

func usable(img Image) bool {
	if img.Badge {
		return false
	}
	lower := strings.ToLower(img.URL)
	if strings.HasSuffix(lower, ".svg") {
		return false
	}
	if img.Width > 0 && img.Width < 300 {
		return false
	}
	if img.Height > 0 && img.Height < 150 {
		return false
	}
	return true
}

func isBadge(src string, width, height int) bool {
	if strings.Contains(strings.ToLower(src), "/badges/") {
		return true
	}
	return (width > 0 && width < 200) || (height > 0 && height < 120)
}

func attrsOf(tag string) map[string]string {
	attrs := make(map[string]string)
	for _, m := range attrRE.FindAllStringSubmatch(tag, -1) {
		key := strings.ToLower(m[1])
		val := m[3]
		if val == "" {
			val = m[4]
		}
		attrs[key] = strings.TrimSpace(val)
	}
	return attrs
}

// figureRanges returns byte ranges covered by <figure>…</figure>, so an image
// can be told apart from standalone art.
func figureRanges(body string) [][2]int {
	var ranges [][2]int
	for _, open := range figOpen.FindAllStringIndex(body, -1) {
		end := figEnd.FindStringIndex(body[open[0]:])
		if end == nil {
			ranges = append(ranges, [2]int{open[0], len(body)})
			continue
		}
		ranges = append(ranges, [2]int{open[0], open[0] + end[1]})
	}
	return ranges
}

func inRanges(ranges [][2]int, pos int) bool {
	for _, r := range ranges {
		if pos >= r[0] && pos < r[1] {
			return true
		}
	}
	return false
}

func themeOf(class string) string {
	for _, part := range strings.Fields(strings.ToLower(class)) {
		if part == "theme-light" {
			return "light"
		}
		if part == "theme-dark" {
			return "dark"
		}
	}
	return ""
}
