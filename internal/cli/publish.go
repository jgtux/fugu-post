package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/jgtux/fugu-post/internal/linkedin"
	"github.com/jgtux/fugu-post/internal/store"
	"github.com/spf13/cobra"
)

// publish is deliberately separated from draft approve and asks for a final
// confirmation: the review loop ends here, with a human keystroke.
var publishCmd = &cobra.Command{
	Use:   "publish <draft-id>",
	Short: "Publish an approved draft (asks for confirmation)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parseID(args[0])
		if err != nil {
			return err
		}
		cfg, err := loadConfig()
		if err != nil {
			return err
		}
		if err := requirePersonURN(cfg.PersonURN); err != nil {
			return err
		}
		provider, err := loadToken(cfg)
		if err != nil {
			return err
		}
		st, err := store.Open(cfg.DraftsDB)
		if err != nil {
			return err
		}
		defer st.Close()

		d, err := st.GetDraft(id)
		if err != nil {
			return err
		}
		if d.State != store.StateApproved {
			return fmt.Errorf("draft #%d is %s — only approved drafts publish (run `fugupost draft approve %d`)",
				id, d.State, id)
		}

		fmt.Printf("About to publish draft #%d to your profile (%s):\n\n%s\n\n",
			id, cfg.Visibility, d.Body)
		if !confirm("Publish now?") {
			return errors.New("aborted — the draft stays approved")
		}

		postID, err := linkedin.NewClient(provider).PostText(cmd.Context(), cfg.PersonURN, d.Body, cfg.Visibility)
		if err != nil {
			return err
		}
		if err := st.MarkPublished(id, postID); err != nil {
			return err
		}
		fmt.Printf("published. post id: %s\n", postID)
		return nil
	},
}

func confirm(question string) bool {
	fmt.Printf("%s [y/N] ", question)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	line = strings.ToLower(strings.TrimSpace(line))
	return line == "y" || line == "yes" || line == "s" || line == "sim"
}
