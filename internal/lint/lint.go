// Package lint checks the mechanically decidable rules in rules.md. The
// ban-list catches clichés; this catches structure: length, hashtags, hook
// shape, emoji count, fake formatting and code in the body.
package lint

import (
	"fmt"
	"regexp"
	"strings"
)

// Violation is one broken rule. Hard violations block `draft approve` unless
// --force is passed; soft ones are printed and left to the human.
type Violation struct {
	Rule    int
	Message string
	Hard    bool
}

func (v Violation) String() string {
	return fmt.Sprintf("rule %d: %s", v.Rule, v.Message)
}

var (
	hashtagRE = regexp.MustCompile(`#[\p{L}\p{N}_]+`)
	baitRE    = regexp.MustCompile(`(?i)\b(comment\s+["']?(yes|sim)|tag\s+(someone|a friend)|agree\s*\?|who'?s with me)\b`)
)

// Rules returns every mechanical violation in body, ordered by rule number.
func Rules(body string) []Violation {
	var out []Violation
	add := func(rule int, hard bool, format string, args ...any) {
		out = append(out, Violation{Rule: rule, Hard: hard, Message: fmt.Sprintf(format, args...)})
	}

	hook := firstLine(body)
	if strings.HasSuffix(strings.TrimSpace(hook), "?") {
		add(1, false, "the hook is a question (measured −34%% likes)")
	}
	if n := len([]rune(hook)); n > 140 {
		add(1, false, "hook is %d characters; the feed folds at ~140", n)
	}

	n := len([]rune(body))
	switch {
	case n > 3000:
		add(4, true, "%d characters — 3,000 is the hard ceiling", n)
	case n > 2500:
		add(4, false, "%d characters — target is 1,300–2,500", n)
	case n < 400:
		add(4, true, "%d characters — never publish under 400", n)
	case n < 1300:
		add(4, false, "%d characters — target is 1,300–2,500", n)
	}

	if tags := hashtagRE.FindAllString(body, -1); len(tags) > 3 {
		add(9, true, "%d hashtags (%s) — the limit is 3", len(tags), strings.Join(tags, " "))
	}

	if n := countEmoji(body); n > 3 {
		add(7, false, "%d emojis — the cap is 3", n)
	}
	if idx := fakeBoldIndex(body); idx >= 0 {
		add(8, true, "Unicode fake bold/italic at byte %d breaks screen readers", idx)
	}
	if strings.Contains(body, "```") {
		add(10, true, "fenced code block in the body — ship code as a screenshot")
	} else if hasIndentedCode(body) {
		add(10, false, "indented code in the body — LinkedIn strips the indentation")
	}
	if n := strings.Count(body, "—"); n > 0 {
		add(34, true, "%d em dash(es) — use commas, colons or full stops", n)
	}
	if m := baitRE.FindString(body); m != "" {
		add(3, true, "engagement bait: %q", m)
	}

	return out
}

// Hard reports whether any violation must block approval.
func Hard(vs []Violation) bool {
	for _, v := range vs {
		if v.Hard {
			return true
		}
	}
	return false
}

func firstLine(body string) string {
	if i := strings.IndexByte(body, '\n'); i >= 0 {
		return body[:i]
	}
	return body
}

func countEmoji(s string) int {
	n := 0
	for _, r := range s {
		if (r >= 0x1F000 && r <= 0x1FAFF) || (r >= 0x2600 && r <= 0x27BF) {
			n++
		}
	}
	return n
}

// fakeBoldIndex finds mathematical alphanumeric symbols (𝗯𝗼𝗹𝗱, 𝑖𝑡𝑎𝑙𝑖𝑐),
// the usual way an LLM fakes emphasis on LinkedIn. Returns -1 when absent.
func fakeBoldIndex(s string) int {
	for i, r := range s {
		if r >= 0x1D400 && r <= 0x1D7FF {
			return i
		}
	}
	return -1
}

// hasIndentedCode looks for a line starting with a tab or four spaces after a
// blank line, the shape that turns into an unreadable wall on LinkedIn.
func hasIndentedCode(body string) bool {
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		if i == 0 || strings.TrimSpace(lines[i-1]) != "" {
			continue
		}
		if strings.HasPrefix(line, "\t") || strings.HasPrefix(line, "    ") {
			return true
		}
	}
	return false
}
