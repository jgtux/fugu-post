// Package compose generates draft candidates: article or topic → N distinct
// posts in the author's voice. The system prompt (voice, rules, ban-list)
// comes from style; this package only builds the user prompt, calls the LLM,
// parses candidates and persists them with provenance.
package compose

import (
	"context"
	"fmt"
	"strings"

	"github.com/jgtux/fugu-post/internal/llm"
	"github.com/jgtux/fugu-post/internal/store"
	"github.com/jgtux/fugu-post/internal/style"
)

// CandidateSep is the marker the model must place between candidates. A
// plain marker line parses more reliably than JSON when models wrap output
// in markdown fences.
const CandidateSep = "===CANDIDATE==="

// Generator is the slice of the LLM client compose needs. Fakes implement it.
type Generator interface {
	Chat(ctx context.Context, msgs []llm.Message) (string, error)
}

type Service struct {
	gen   Generator
	store *store.Store
	style style.Assembler
	model string
}

func New(gen Generator, st *store.Store, as style.Assembler, model string) *Service {
	return &Service{gen: gen, store: st, style: as, model: model}
}

const userTemplate = `SOURCE MATERIAL:
%s

Draft %d distinct candidate LinkedIn posts from this material. Requirements:
- Same voice in all of them, but genuinely different structures (do not
  re-emit the same post with synonyms).
- Write in Brazilian Portuguese, regardless of the language of the source.
- The post must stand alone: full value without any click.
- If the source names a link, use it in the body as the rules describe.
- No hashtags unless the rules allow them and the topic genuinely needs one.
- Separate the candidates with a line containing exactly %s (nothing else).
- Output the post text only. No titles, labels, markdown headings, horizontal
  rules, image notes, timing advice, or self-assessment.
- No preamble, no explanations.`

// NewDrafts generates n candidates and persists each as a draft. Returns
// the draft ids in generation order.
func (s *Service) NewDrafts(ctx context.Context, source string, n int) ([]int64, error) {
	if strings.TrimSpace(source) == "" {
		return nil, fmt.Errorf("compose: empty source material")
	}
	if n < 1 {
		n = 1
	}

	raw, err := s.gen.Chat(ctx, []llm.Message{
		{Role: "system", Content: s.style.SystemPrompt()},
		{Role: "user", Content: fmt.Sprintf(userTemplate, source, n, CandidateSep)},
	})
	if err != nil {
		return nil, err
	}

	candidates := parseCandidates(raw)
	if len(candidates) > n {
		candidates = candidates[:n]
	}
	if len(candidates) == 0 {
		return nil, fmt.Errorf("compose: model returned no candidates; raw output starts with: %.200s", raw)
	}

	var ids []int64
	for _, body := range candidates {
		id, err := s.store.InsertDraft(body, source, s.model, "")
		if err != nil {
			return ids, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// parseCandidates splits the raw output on the separator and keeps
// non-empty, non-duplicate candidates.
func parseCandidates(raw string) []string {
	var out []string
	seen := make(map[string]bool)
	for _, part := range strings.Split(raw, CandidateSep) {
		body := strings.TrimSpace(part)
		body = strings.Trim(body, "`")
		body = stripHeading(body)
		if body == "" {
			continue
		}
		key := strings.ToLower(strings.Join(strings.Fields(body), " "))
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, body)
	}
	return out
}

// stripHeading removes a leading "Candidato 1 — ..." style label and a
// horizontal rule the model sometimes wraps around the post despite the
// prompt. Left in, they become part of the published text.
func stripHeading(body string) string {
	lines := strings.Split(body, "\n")
	if len(lines) > 0 {
		first := strings.ToLower(strings.TrimLeft(strings.TrimSpace(lines[0]), "*#_ "))
		if strings.HasPrefix(first, "candidato") || strings.HasPrefix(first, "candidate") {
			lines = lines[1:]
		}
	}
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		lines = lines[1:]
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
