package cli

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/jgtux/fugu-post/internal/compose"
	"github.com/jgtux/fugu-post/internal/config"
	"github.com/jgtux/fugu-post/internal/llm"
	"github.com/jgtux/fugu-post/internal/store"
	"github.com/jgtux/fugu-post/internal/style"
	"github.com/spf13/cobra"
)

var (
	draftArticle string
	draftTopic   string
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
	draftNewCmd.Flags().IntVar(&draftCount, "n", 3,
		"number of candidates to generate")
	draftCmd.AddCommand(draftNewCmd, draftListCmd, draftShowCmd, draftEditCmd, draftApproveCmd)
	rootCmd.AddCommand(draftCmd)
}

// openServices loads config, style and the store; it fails fast on a missing
// rules file because mechanics rules are never optional for drafting.
func openServices() (config.Config, *store.Store, style.Assembler, error) {
	cfg, err := loadConfig()
	if err != nil {
		return config.Config{}, nil, style.Assembler{}, err
	}
	as, err := style.Load(cfg.RulesFile, cfg.BanListFile, cfg.CorpusDir, 8)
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
	Short: "Generate candidate drafts from an article or a topic",
	RunE: func(cmd *cobra.Command, args []string) error {
		source := draftTopic
		if draftArticle != "" {
			data, err := os.ReadFile(draftArticle)
			if err != nil {
				return fmt.Errorf("reading article: %w", err)
			}
			source = string(data)
		}
		if strings.TrimSpace(source) == "" {
			return fmt.Errorf("no source material — use --article <path> or --topic \"...\"")
		}

		cfg, st, as, err := openServices()
		if err != nil {
			return err
		}
		defer st.Close()

		gen := llm.NewClient(cfg.LLMBaseURL, cfg.LLMAPIKey, cfg.LLMModel, cfg.LLMFallback)
		ids, err := compose.New(gen, st, as, cfg.LLMModel).NewDrafts(cmd.Context(), source, draftCount)
		if err != nil {
			return err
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
		fmt.Printf("draft #%d  state=%s  model=%s\nsource: %.120s\n\n%s\n",
			d.ID, d.State, d.Model, d.Source, d.Body)
		if v := as.Violations(d.Body); len(v) > 0 {
			fmt.Printf("\n[ban-list violations: %s]\n", strings.Join(v, "; "))
		}
		return nil
	},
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
