package lint

import (
	"strings"
	"testing"
)

func body(n int) string { return strings.Repeat("a", n) }

func TestCleanBodyHasNoViolations(t *testing.T) {
	b := "Um hook curto.\n\n" + body(1500)
	if vs := Rules(b); len(vs) != 0 {
		t.Fatalf("unexpected: %v", vs)
	}
}

func TestHardViolations(t *testing.T) {
	cases := []struct {
		name string
		body string
		rule int
	}{
		{"too long", "hook\n\n" + body(3100), 4},
		{"too short", "hook\n\n" + body(100), 4},
		{"hashtags", "hook\n\n" + body(1500) + " #a #b #c #d", 9},
		{"fake bold", "hook\n\n" + body(100) + " 𝗯𝗼𝗹𝗱 " + body(1300), 8},
		{"code fence", "hook\n\n" + body(1500) + "\n```\nx\n```", 10},
		{"bait", "hook\n\n" + body(1500) + "\nComment YES if you agree", 3},
		{"em dash", "hook\n\n" + body(1500) + " — e pronto", 34},
	}
	for _, c := range cases {
		vs := Rules(c.body)
		found := false
		for _, v := range vs {
			if v.Rule == c.rule && v.Hard {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no hard rule %d in %v", c.name, c.rule, vs)
		}
	}
}

func TestSoftViolations(t *testing.T) {
	vs := Rules("Vale a pena?\n\n" + body(900) + " 🚀🚀🚀🚀")
	var got []int
	for _, v := range vs {
		if !v.Hard {
			got = append(got, v.Rule)
		}
	}
	want := map[int]bool{1: true, 7: true, 4: true}
	for _, r := range got {
		delete(want, r)
	}
	if len(want) != 0 {
		t.Errorf("missing soft rules %v in %v", want, vs)
	}
}

func TestThreeHashtagsAreFine(t *testing.T) {
	b := "hook\n\n" + body(1500) + " #Python #OCR #Vision"
	for _, v := range Rules(b) {
		if v.Rule == 9 {
			t.Fatalf("three hashtags flagged: %v", v)
		}
	}
}
