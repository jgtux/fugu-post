package feed

import (
	"strings"
	"testing"
)

const sample = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel>
  <title>fugu.cafe</title>
  <item>
    <title>Python: Reading check-digit codes</title>
    <link>https://fugu.cafe/posts/python-check-digit-ocr.html</link>
    <description>Barcodes and IBANs from degraded images.</description>
    <guid>https://fugu.cafe/posts/python-check-digit-ocr.html</guid>
    <pubDate>Fri, 20 Nov 2026 00:00:00 +0000</pubDate>
  </item>
  <item>
    <title>No link item</title>
    <description>must be skipped</description>
  </item>
</channel></rss>`

func TestParse(t *testing.T) {
	arts, err := Parse(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	if len(arts) != 1 {
		t.Fatalf("got %d articles, want 1 (item without link is skipped)", len(arts))
	}
	a := arts[0]
	if a.Link != "https://fugu.cafe/posts/python-check-digit-ocr.html" {
		t.Errorf("link = %q", a.Link)
	}
	if a.Title != "Python: Reading check-digit codes" {
		t.Errorf("title = %q", a.Title)
	}
	if a.Published.IsZero() {
		t.Error("date did not parse")
	}
}

func TestParseEmptyFeed(t *testing.T) {
	arts, err := Parse(strings.NewReader(`<rss version="2.0"><channel></channel></rss>`))
	if err != nil {
		t.Fatal(err)
	}
	if len(arts) != 0 {
		t.Fatalf("got %d articles, want 0", len(arts))
	}
}

func TestParseInvalidXML(t *testing.T) {
	if _, err := Parse(strings.NewReader("not xml")); err == nil {
		t.Fatal("expected an error for invalid XML")
	}
}

func TestParseHakyllDate(t *testing.T) {
	in := `<rss version="2.0"><channel><item>
<title>x</title><link>https://example.com/x</link>
<pubDate>Fri, 20 Nov 2026 00:00:00 UT</pubDate>
</item></channel></rss>`
	arts, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(arts) != 1 || arts[0].Published.IsZero() {
		t.Fatalf("date did not parse: %+v", arts)
	}
	if got := arts[0].Published.Format("2006-01-02"); got != "2026-11-20" {
		t.Errorf("date = %s", got)
	}
}

func TestParseStripsHTMLFromDescription(t *testing.T) {
	in := `<rss version="2.0"><channel><item>
<title>x</title><link>https://example.com/x</link>
<description>&lt;figure&gt;&lt;img src="/a.webp"&gt;&lt;/figure&gt; A real sentence.</description>
</item></channel></rss>`
	arts, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if got := arts[0].Description; got != "A real sentence." {
		t.Errorf("description = %q", got)
	}
}
