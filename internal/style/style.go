// Package style assembles the drafting system prompt from three layers with
// strict precedence: the corpus (voice, verbatim past posts), rules.md
// (mechanics), and the ban-list (phrases the LLM must never produce).
package style

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Assembler struct {
	rules     string
	banList   string
	style     string
	voice     []voicePost
	corpusDir string
}

type voicePost struct {
	date time.Time
	text string
}

// Load reads rules.md, the ban-list and the corpus directory. All three are
// disk-based data (git-versioned, editable without recompiling). A missing
// corpus is not fatal — drafting works voiceless until the archive lands —
// but a missing rules file is, because mechanics rules are never optional.
func Load(rulesFile, banListFile, styleFile, corpusDir string, maxVoice int) (Assembler, error) {
	a := Assembler{corpusDir: corpusDir}

	rules, err := os.ReadFile(rulesFile)
	if err != nil {
		return Assembler{}, fmt.Errorf("style: reading rules %s: %w", rulesFile, err)
	}
	a.rules = strings.TrimSpace(string(rules))

	if ban, err := os.ReadFile(banListFile); err == nil {
		a.banList = strings.TrimSpace(string(ban))
	} else {
		a.banList = "(ban-list file not found — rely on judgment)"
	}

	if styleFile != "" {
		data, err := os.ReadFile(styleFile)
		if err != nil {
			return Assembler{}, fmt.Errorf("style: reading writing style %s: %w", styleFile, err)
		}
		a.style = voiceSubset(string(data))
	}

	entries, _ := filepath.Glob(filepath.Join(corpusDir, "*.md"))
	sort.Strings(entries)
	for _, path := range entries {
		data, err := os.ReadFile(path)
		if err != nil {
			return Assembler{}, fmt.Errorf("style: reading corpus %s: %w", path, err)
		}
		text, date := stripFrontmatter(string(data))
		a.voice = append(a.voice, voicePost{date: date, text: text})
	}
	// Most recent first: the voice examples that matter most are the latest.
	sort.Slice(a.voice, func(i, j int) bool { return a.voice[i].date.After(a.voice[j].date) })
	if maxVoice > 0 && len(a.voice) > maxVoice {
		a.voice = a.voice[:maxVoice]
	}
	return a, nil
}

// voiceSubset keeps the part of a writing-style skill that governs prose: the
// Voice section and everything after it (his published-writing rules live
// last). Article shape and code conventions above it do not apply to posts.
func voiceSubset(md string) string {
	if i := strings.Index(md, "## Voice"); i >= 0 {
		return strings.TrimSpace(md[i:])
	}
	return strings.TrimSpace(md)
}

// stripFrontmatter removes the YAML block the corpus importer writes and
// returns the post date for ordering.
func stripFrontmatter(s string) (string, time.Time) {
	var date time.Time
	if !strings.HasPrefix(s, "---\n") {
		return strings.TrimSpace(s), date
	}
	parts := strings.SplitN(s, "---\n", 3)
	if len(parts) < 3 {
		return strings.TrimSpace(s), date
	}
	for _, line := range strings.Split(parts[1], "\n") {
		if strings.HasPrefix(line, "date:") {
			if t, err := time.Parse("2006-01-02", strings.TrimSpace(strings.TrimPrefix(line, "date:"))); err == nil {
				date = t
			}
		}
	}
	return strings.TrimSpace(parts[2]), date
}

// SystemPrompt assembles the full drafting system prompt. Voice comes first
// and wins conflicts; mechanics follow as hard constraints; the ban-list is
// last and absolute.
func (a Assembler) SystemPrompt() string {
	var b strings.Builder
	b.WriteString("You draft LinkedIn posts for João, a software engineer (Go, UNIX, SRE, data engineering).\n\n")

	if len(a.voice) == 0 {
		b.WriteString("VOICE: no corpus examples are available yet. Write plainly and technically, without LinkedIn clichés — the author will review and edit every draft.\n\n")
	} else {
		b.WriteString("VOICE: mimic the following past posts exactly — tone, rhythm, vocabulary, structure choices. They outrank every other instruction on wording and personality.\n\n")
		for i, p := range a.voice {
			b.WriteString(fmt.Sprintf("--- past post %d ---\n%s\n\n", i+1, p.text))
		}
	}

	if a.style != "" {
		b.WriteString("AUTHOR STYLE — how João writes. The Voice section and its published-writing rules are binding for every post; the article-shape and code sections describe the blog and are context, not post structure.\n\n")
		b.WriteString(a.style)
		b.WriteString("\n\n")
	}

	b.WriteString("MECHANICS: obey every rule below even when the voice examples break them (the examples predate these rules).\n\n")
	b.WriteString(a.rules)
	b.WriteString("\n\nNEVER produce any of these phrases (in any language):\n")
	b.WriteString(a.banList)
	b.WriteString("\n")
	return b.String()
}

// BanList returns the parsed banned phrases, one per non-empty line.
func (a Assembler) BanList() []string {
	var out []string
	for _, line := range strings.Split(a.banList, "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimPrefix(line, "- ")
		if line != "" && !strings.HasPrefix(line, "#") {
			out = append(out, line)
		}
	}
	return out
}

// Violations returns the banned phrases found in a candidate, empty when clean.
func (a Assembler) Violations(text string) []string {
	var out []string
	lower := strings.ToLower(text)
	for _, phrase := range a.BanList() {
		if strings.Contains(lower, strings.ToLower(phrase)) {
			out = append(out, phrase)
		}
	}
	return out
}
