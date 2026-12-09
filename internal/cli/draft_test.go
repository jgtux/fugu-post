package cli

import (
	"context"
	"os"
	"testing"
)

func TestFeedCut(t *testing.T) {
	long := "aaaa bbbb cccc dddd"
	got, hidden := feedCut(long, 10)
	if got != "aaaa bbbb" || hidden != len(long)-9 {
		t.Errorf("got %q hidden %d", got, hidden)
	}
	if got, hidden := feedCut("short", 200); got != "short" || hidden != 0 {
		t.Errorf("short body: %q %d", got, hidden)
	}
	// No space anywhere: cut exactly at the limit instead of returning "".
	got, hidden = feedCut("abcdefghij", 4)
	if got != "abcd" || hidden != 6 {
		t.Errorf("unbroken: %q %d", got, hidden)
	}
	// Runes, not bytes.
	got, _ = feedCut("ação ção", 4)
	if got != "ação" {
		t.Errorf("unicode: %q", got)
	}
}

func TestResolveImageLocalAndMissing(t *testing.T) {
	f, err := os.CreateTemp("", "img-*.png")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	f.Close()

	img, path, cleanup, err := resolveImage(context.Background(), f.Name(), "")
	if err != nil || path != f.Name() || img.URL != f.Name() {
		t.Fatalf("local: %+v %q %v", img, path, err)
	}
	cleanup()
	if _, err := os.Stat(f.Name()); err != nil {
		t.Errorf("cleanup removed a user file: %v", err)
	}

	if _, _, _, err := resolveImage(context.Background(), "/nope/missing.png", ""); err == nil {
		t.Error("missing file must fail")
	}
	if _, _, _, err := resolveImage(context.Background(), "2", ""); err == nil {
		t.Error("index without a link must fail")
	}
}
