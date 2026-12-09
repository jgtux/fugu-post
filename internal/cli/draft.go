package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"unicode"

	"github.com/jgtux/fugu-post/internal/article"
	"github.com/jgtux/fugu-post/internal/compose"
	"github.com/jgtux/fugu-post/internal/config"
	"github.com/jgtux/fugu-post/internal/feed"
	"github.com/jgtux/fugu-post/internal/lint"
	"github.com/jgtux/fugu-post/internal/llm"
	"github.com/jgtux/fugu-post/internal/og"
	"github.com/jgtux/fugu-post/internal/store"
	"github.com/jgtux/fugu-post/internal/style"
	"github.com/spf13/cobra"
)

var (
	draftArticle string
	draftTopic   string
	draftFromRSS bool
	draftCount   int
)

var draftCmd = &cobra.Command{
	Use:   "draft",
	Short: "Generate and manage post drafts (review before publish is mandatory)",
}

func init() {
	draftNewCmd.Flags().StringVar(&draftArticle, "article", "",
		"path to the source article (markdown)")
	draftNewCmd.Flags().StringVar(&draftTopic, "topic", "",
		"topic description as source material (when there is no article)")
	draftNewCmd.Flags().BoolVar(&draftFromRSS, "from-rss", false,
		"draft from the newest article in feed_url not yet drafted from")
	draftNewCmd.Flags().IntVar(&draftCount, "n", 3,
		"number of candidates to generate")
	draftApproveCmd.Flags().BoolVar(&approveForce, "force", false,
		"approve even when a hard rule is broken")
	draftCmd.AddCommand(draftNewCmd, draftListCmd, draftShowCmd, draftPreviewCmd, draftEditCmd, draftApproveCmd, draftReopenCmd)
	rootCmd.AddCommand(draftCmd)
}

// openServices loads config, style and the store; it fails fast on a missing
// rules file because mechanics rules are never optional for drafting.
func openServices() (config.Config, *store.Store, style.Assembler, error) {
	cfg, err := loadConfig()
	if err != nil {
		return config.Config{}, nil, style.Assembler{}, err
	}
	as, err := style.Load(cfg.RulesFile, cfg.BanListFile, cfg.WritingStyleFile, cfg.CorpusDir, 8)
	if err != nil {
		return config.Config{}, nil, style.Assembler{}, err
	}
	st, err := store.Open(cfg.DraftsDB)
	if err != nil {
		return config.Config{}, nil, style.Assembler{}, err
	}
	return cfg, st, as, nil
}

var draftNewCmd = &cobra.Command{
	Use:   "new",
	Short: "Generate candidate drafts from an article, a topic, or the blog feed",
	RunE: func(cmd *cobra.Command, args []string) error {
		if draftFromRSS && (draftArticle != "" || draftTopic != "") {
			return fmt.Errorf("--from-rss cannot be combined with --article or --topic")
		}

		cfg, st, as, err := openServices()
		if err != nil {
			return err
		}
		defer st.Close()

		source, seenURL, err := draftSource(cmd.Context(), cfg, st)
		if err != nil {
			return err
		}

		if cfg.LLMAPIKey == "" {
			return fmt.Errorf("config: no llm_api_key — create a key with the model provider and set llm_api_key (or FUGUPOST_LLM_API_KEY)")
		}
		gen := llm.NewClient(cfg.LLMBaseURL, cfg.LLMAPIKey, cfg.LLMModel, cfg.LLMFallback, cfg.LLMReasoningEffort)
		ids, err := compose.New(gen, st, as, cfg.LLMModel).NewDrafts(cmd.Context(), source, draftCount)
		if err != nil {
			return err
		}
		// Mark the article only after drafts persisted: a failed model call
		// must leave the article eligible for the next attempt.
		if seenURL != "" {
			if err := st.MarkArticle(seenURL); err != nil {
				return err
			}
		}

		fmt.Printf("generated %d drafts:\n", len(ids))
		for _, id := range ids {
			d, err := st.GetDraft(id)
			if err != nil {
				return err
			}
			violations := as.Violations(d.Body)
			note := ""
			if len(violations) > 0 {
				note = fmt.Sprintf("  [ban-list: %s]", strings.Join(violations, "; "))
			}
			fmt.Printf("  #%d  %s%s\n", id, firstLine(d.Body, 70), note)
		}
		fmt.Println("next: `fugupost draft show <id>` then `fugupost draft edit <id>`")
		return nil
	},
}

// draftSource resolves the material for `draft new` and, when the material
// came from the feed, the URL to mark as seen. Every source is normalized to
// the same shape: optional structured fields, then the body.
func draftSource(ctx context.Context, cfg config.Config, st *store.Store) (source, seenURL string, err error) {
	switch {
	case draftFromRSS:
		return sourceFromFeed(ctx, cfg, st)
	case draftArticle != "":
		data, err := os.ReadFile(draftArticle)
		if err != nil {
			return "", "", fmt.Errorf("reading article: %w", err)
		}
		return articleSource("", article.Parse(string(data))), "", nil
	case draftTopic != "":
		return draftTopic, "", nil
	}
	return "", "", fmt.Errorf("no source material — use --article <path>, --topic \"...\" or --from-rss")
}

// sourceFromFeed picks the newest feed item that never produced a draft.
// The URL is the deduplication key, so it is returned for later marking.
func sourceFromFeed(ctx context.Context, cfg config.Config, st *store.Store) (string, string, error) {
	articles, err := feed.Fetch(ctx, cfg.FeedURL)
	if err != nil {
		return "", "", err
	}
	// Newest first; undated items keep their feed position at the end.
	sort.SliceStable(articles, func(i, j int) bool {
		return articles[i].Published.After(articles[j].Published)
	})
	for _, a := range articles {
		seen, err := st.SeenArticle(a.Link)
		if err != nil {
			return "", "", err
		}
		if seen {
			continue
		}
		src := articleSource(a.Link, article.Article{
			Title: a.Title, Description: a.Description,
		})
		return src, a.Link, nil
	}
	return "", "", fmt.Errorf("no new articles in %s — every item was already drafted", cfg.FeedURL)
}

// articleSource renders structured fields followed by the body. The link is
// included verbatim so the post can cite the article it promotes.
func articleSource(link string, a article.Article) string {
	var b strings.Builder
	if a.Title != "" {
		fmt.Fprintf(&b, "TITLE: %s\n", a.Title)
	}
	if a.Description != "" {
		fmt.Fprintf(&b, "DESCRIPTION: %s\n", a.Description)
	}
	if a.OGImage != "" {
		fmt.Fprintf(&b, "COVER IMAGE: %s\n", a.OGImage)
	}
	if link != "" {
		fmt.Fprintf(&b, "LINK: %s\n", link)
	}
	b.WriteString("\n")
	b.WriteString(strings.TrimSpace(a.Body))
	return b.String()
}

var draftListCmd = &cobra.Command{
	Use:   "list",
	Short: "List drafts, newest first",
	RunE: func(cmd *cobra.Command, args []string) error {
		_, st, _, err := openServices()
		if err != nil {
			return err
		}
		defer st.Close()

		drafts, err := st.ListDrafts()
		if err != nil {
			return err
		}
		for _, d := range drafts {
			fmt.Printf("#%-4d %-10s %-19s %s\n", d.ID, d.State,
				d.CreatedAt.Format("2006-01-02 15:04"), firstLine(d.Body, 60))
		}
		return nil
	},
}

var draftShowCmd = &cobra.Command{
	Use:   "show <id>",
	Short: "Print a draft with its provenance",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parseID(args[0])
		if err != nil {
			return err
		}
		_, st, as, err := openServices()
		if err != nil {
			return err
		}
		defer st.Close()

		d, err := st.GetDraft(id)
		if err != nil {
			return err
		}
		fmt.Printf("draft #%d  state=%s  model=%s\nsource: %s\n\n%s\n",
			d.ID, d.State, d.Model, firstLine(d.Source, 120), d.Body)
		if v := as.Violations(d.Body); len(v) > 0 {
			fmt.Printf("\n[ban-list violations: %s]\n", strings.Join(v, "; "))
		}
		return nil
	},
}

var draftPreviewCmd = &cobra.Command{
	Use:   "preview <id>",
	Short: "Show the draft as it appears in the feed before \"see more\"",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parseID(args[0])
		if err != nil {
			return err
		}
		_, st, as, err := openServices()
		if err != nil {
			return err
		}
		defer st.Close()

		d, err := st.GetDraft(id)
		if err != nil {
			return err
		}

		visible, hidden := feedCut(d.Body, 200)
		link := linkInText(d.Body)
		fmt.Printf("draft #%d  %d caracteres  primeira linha: %d\n",
			d.ID, len([]rune(d.Body)), len([]rune(firstLine(d.Body, 10_000))))
		if link != "" {
			fmt.Printf("imagem: card do link, montado a partir do og:image da página\n\n")
		} else {
			fmt.Printf("imagem: nenhuma anexada (regra 13 exige uma)\n\n")
		}
		fmt.Println("--- feed até o \"ver mais\" (~200 caracteres) ---")
		fmt.Println(visible)
		fmt.Println("---")
		if hidden == 0 {
			fmt.Println("o post inteiro cabe antes do corte")
		} else {
			fmt.Printf("oculto atrás do \"ver mais\": %d caracteres\n", hidden)
		}
		if link != "" {
			i := strings.Index(d.Body, link)
			line := strings.Count(d.Body[:i], "\n") + 1
			pos := "fora"
			if i < len(visible) {
				pos = "dentro"
			}
			fmt.Printf("link: linha %d, %s do trecho visível\n", line, pos)
			card, html, err := og.FetchPage(cmd.Context(), link)
			if err != nil {
				fmt.Printf("card: indisponível agora (%v)\n", err)
			} else {
				img := og.BestImage(link, html, card.Image)
				fmt.Printf("card:\n  título: %s\n  descrição: %s\n  imagem: %s",
					card.Title, card.Description, img.URL)
				if img.Alt != "" {
					fmt.Printf(" (%s)", img.Alt)
				}
				fmt.Println()
				if card.Image != "" && card.Image != img.URL {
					fmt.Printf("  og:image: %s\n", card.Image)
				}
				fmt.Println("imagens do artigo (índice para --image):")
				for i, im := range og.Images(link, html) {
					mark := " "
					if im.URL == img.URL {
						mark = "*"
					}
					note := ""
					if r := imgReason(im); r != "" {
						note = "  [" + r + "]"
					} else if im.Alt != "" {
						note = "  (" + im.Alt + ")"
					}
					fmt.Printf("  %s %d  %s%s\n", mark, i, im.URL, note)
				}
			}
		}
		if v := as.Violations(d.Body); len(v) > 0 {
			fmt.Printf("[ban-list violations: %s]\n", strings.Join(v, "; "))
		}
		printRules(d.Body)
		return nil
	},
}

// printRules surfaces mechanically checkable rules.md violations; empty output
// when the body is clean.
func printRules(body string) {
	vs := lint.Rules(body)
	if len(vs) == 0 {
		return
	}
	fmt.Println("rules (rules.md):")
	for _, v := range vs {
		sev := "soft"
		if v.Hard {
			sev = "hard"
		}
		fmt.Printf("  [%s] %s\n", sev, v)
	}
}

// imgReason says why an article image is not a thumbnail candidate.
func imgReason(im og.Image) string {
	lower := strings.ToLower(im.URL)
	switch {
	case strings.Contains(lower, "/badges/"):
		return "badge"
	case strings.HasSuffix(lower, ".svg"):
		return "svg, rasterizado 2x no upload"
	case im.Width > 0 && im.Width < 300:
		return "small"
	case im.Height > 0 && im.Height < 150:
		return "small"
	}
	return ""
}

// feedCut returns the part of the body LinkedIn shows before "see more" and
// how many characters stay hidden. The cut is approximate (device-dependent)
// and backs off to the nearest space so a word never ends up halved.
func feedCut(body string, limit int) (string, int) {
	r := []rune(body)
	if len(r) <= limit {
		return body, 0
	}
	cut := limit
	for cut > 0 && !unicode.IsSpace(r[cut]) {
		cut--
	}
	if cut == 0 {
		cut = limit
	}
	return string(r[:cut]), len(r) - cut
}

var draftEditCmd = &cobra.Command{
	Use:   "edit <id>",
	Short: "Open the draft in $EDITOR and save the result as edited",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parseID(args[0])
		if err != nil {
			return err
		}
		_, st, _, err := openServices()
		if err != nil {
			return err
		}
		defer st.Close()

		d, err := st.GetDraft(id)
		if err != nil {
			return err
		}

		tmp, err := os.CreateTemp("", "fugupost-draft-*.md")
		if err != nil {
			return err
		}
		defer os.Remove(tmp.Name())
		if _, err := tmp.WriteString(d.Body + "\n"); err != nil {
			tmp.Close()
			return err
		}
		tmp.Close()

		editor := firstEnv("FUGUPOST_EDITOR", "VISUAL", "EDITOR")
		if editor == "" {
			editor = "vi"
		}
		ed := exec.Command(editor, tmp.Name())
		ed.Stdin, ed.Stdout, ed.Stderr = os.Stdin, os.Stdout, os.Stderr
		if err := ed.Run(); err != nil {
			return fmt.Errorf("editor %q failed: %w", editor, err)
		}

		body, err := os.ReadFile(tmp.Name())
		if err != nil {
			return err
		}
		if strings.TrimSpace(string(body)) == "" {
			return fmt.Errorf("empty edit — draft %d unchanged", id)
		}
		if err := st.SetBody(id, strings.TrimRight(string(body), "\n")); err != nil {
			return err
		}
		fmt.Printf("draft #%d saved as edited.\nnext: `fugupost draft approve %d`\n", id, id)
		return nil
	},
}

var approveForce bool

var draftReopenCmd = &cobra.Command{
	Use:   "reopen <id>",
	Short: "Return a published draft to approved (for a post deleted on LinkedIn)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parseID(args[0])
		if err != nil {
			return err
		}
		_, st, _, err := openServices()
		if err != nil {
			return err
		}
		defer st.Close()

		if err := st.Reopen(id); err != nil {
			return err
		}
		fmt.Printf("draft #%d reopened as approved.\nnext: `fugupost draft edit %d`, then approve and publish\n", id, id)
		return nil
	},
}

var draftApproveCmd = &cobra.Command{
	Use:   "approve <id>",
	Short: "Mark a draft approved — the only state publish accepts",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parseID(args[0])
		if err != nil {
			return err
		}
		_, st, _, err := openServices()
		if err != nil {
			return err
		}
		defer st.Close()

		d, err := st.GetDraft(id)
		if err != nil {
			return err
		}
		if vs := lint.Rules(d.Body); len(vs) > 0 {
			printRules(d.Body)
			if lint.Hard(vs) && !approveForce {
				return fmt.Errorf("draft #%d breaks hard rules — edit it or pass --force", id)
			}
		}
		if err := st.Approve(id); err != nil {
			return err
		}
		fmt.Printf("draft #%d approved.\nnext: `fugupost publish %d`\n", id, id)
		return nil
	},
}

func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}

func firstLine(s string, max int) string {
	line := strings.SplitN(strings.TrimSpace(s), "\n", 2)[0]
	r := []rune(line)
	if len(r) > max {
		return string(r[:max]) + "…"
	}
	return line
}

func parseID(arg string) (int64, error) {
	var id int64
	if _, err := fmt.Sscanf(strings.TrimSpace(arg), "%d", &id); err != nil {
		return 0, fmt.Errorf("invalid draft id %q", arg)
	}
	return id, nil
}
