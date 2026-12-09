package store

import "testing"

func TestSeenArticles(t *testing.T) {
	s := openTestStore(t)
	url := "https://fugu.cafe/posts/x.html"

	seen, err := s.SeenArticle(url)
	if err != nil {
		t.Fatal(err)
	}
	if seen {
		t.Fatal("article seen before it was marked")
	}

	if err := s.MarkArticle(url); err != nil {
		t.Fatal(err)
	}
	seen, err = s.SeenArticle(url)
	if err != nil {
		t.Fatal(err)
	}
	if !seen {
		t.Fatal("article not seen after marking")
	}

	// Re-marking is a no-op, not a duplicate-key error.
	if err := s.MarkArticle(url); err != nil {
		t.Fatalf("re-marking: %v", err)
	}
}
