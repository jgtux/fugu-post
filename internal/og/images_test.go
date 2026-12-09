package og

import "testing"

func TestBestImageSkipsBadgesAndDarkVariants(t *testing.T) {
	page := `<!doctype html><html><body>
<img src="/images/cover.webp" alt="cover">
<figure><img class="theme-light" src="/images/chart-light.svg" alt="chart">
<img class="theme-dark" src="/images/chart-dark.svg" alt="chart"></figure>
<figure><img src="/images/label.png" alt="label"></figure>
<footer><img src="/images/badges/rss.png" width="88" height="31" alt="RSS"></footer>
</body></html>`

	got := BestImage("https://fugu.cafe/articles/x.html", page, "https://fugu.cafe/images/cover.webp")
	if got.URL != "https://fugu.cafe/images/cover.webp" {
		t.Errorf("best = %q", got.URL)
	}
}

func TestBestImageFallsBackToOGWhenOnlyFurniture(t *testing.T) {
	page := `<footer><img src="/images/badges/rss.png" width="88" height="31"></footer>`
	got := BestImage("https://fugu.cafe/x.html", page, "/images/og.webp")
	if got.URL != "https://fugu.cafe/images/og.webp" {
		t.Errorf("fallback = %q", got.URL)
	}
}

func TestImagesResolveRelative(t *testing.T) {
	imgs := Images("https://fugu.cafe/articles/x.html", `<img src="../images/a.png">`)
	if len(imgs) != 1 || imgs[0].URL != "https://fugu.cafe/images/a.png" {
		t.Fatalf("%+v", imgs)
	}
}
