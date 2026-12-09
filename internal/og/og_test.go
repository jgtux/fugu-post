package og

import "testing"

func TestParseFullCard(t *testing.T) {
	page := `<!doctype html><html><head>
<title>fallback title</title>
<meta content="https://cdn.example.com/a.webp" property="og:image">
<meta property="og:title" content="Python: Reading check-digit codes">
<meta name="description" content="&lt;b&gt;plain&lt;/b&gt; description">
<meta property="og:description" content="Card description &amp; more">
</head><body></body></html>`

	c := Parse("https://fugu.cafe/articles/x.html", page)
	if c.Title != "Python: Reading check-digit codes" {
		t.Errorf("title = %q", c.Title)
	}
	if c.Description != "Card description & more" {
		t.Errorf("description = %q", c.Description)
	}
	if c.Image != "https://cdn.example.com/a.webp" {
		t.Errorf("image = %q", c.Image)
	}
}

func TestParseResolvesRelativeImageAndFallsBack(t *testing.T) {
	page := `<head><title>Only a title</title>
<meta property="og:image" content="/images/a.webp">
</head>`
	c := Parse("https://fugu.cafe/articles/x.html", page)
	if c.Title != "Only a title" {
		t.Errorf("title = %q", c.Title)
	}
	if c.Image != "https://fugu.cafe/images/a.webp" {
		t.Errorf("image = %q", c.Image)
	}
}
