package linkedin

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestArticlePayload(t *testing.T) {
	sc := shareContent{
		ShareCommentary:    commentary{Text: "body"},
		ShareMediaCategory: "ARTICLE",
		Media: []media{{
			Status:      "READY",
			OriginalURL: "https://fugu.cafe/articles/x.html",
			Title:       &textBlock{Text: "T"},
			Description: &textBlock{Text: "D"},
		}},
	}
	b, err := json.Marshal(ugcPost{
		Author:          "urn:li:person:x",
		LifecycleState:  "PUBLISHED",
		SpecificContent: specificContent{ShareContent: sc},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	for _, want := range []string{
		`"shareMediaCategory":"ARTICLE"`,
		`"originalUrl":"https://fugu.cafe/articles/x.html"`,
		`"title":{"text":"T"}`,
		`"description":{"text":"D"}`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("payload missing %s\ngot %s", want, got)
		}
	}
	if strings.Contains(got, `"media":"`) {
		t.Errorf("empty media urn must be omitted: %s", got)
	}
}

func TestArticleThumbnailIsARecord(t *testing.T) {
	b, err := json.Marshal(media{Status: "READY", Thumbnails: []thumbnail{{Type: "image", URN: "urn:li:digitalmediaAsset:1"}}})
	if err != nil {
		t.Fatal(err)
	}
	want := `"thumbnails":[{"type":"image","urn":"urn:li:digitalmediaAsset:1"}]`
	if !strings.Contains(string(b), want) {
		t.Fatalf("payload %s missing %s", b, want)
	}
}
