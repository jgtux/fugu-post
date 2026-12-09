package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/jgtux/fugu-post/internal/linkedin"
	"github.com/jgtux/fugu-post/internal/og"
	"github.com/jgtux/fugu-post/internal/store"
	"github.com/spf13/cobra"
)

var (
	publishImage   string
	publishAsImage bool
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
		if err := cfg.ValidateLinkedIn(); err != nil {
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

		// A URL in the body turns the post into a link share: without an
		// article entity LinkedIn renders the URL as plain text and no card
		// appears, so the card is built here from the page's og: tags.
		var card og.Card
		var image og.Image
		var thumb string
		link := linkInText(d.Body)
		if link != "" {
			var cleanup func()
			card, image, thumb, cleanup = prepareLink(cmd.Context(), link)
			defer cleanup()
		}

		if publishImage != "" {
			over, path, overCleanup, err := resolveImage(cmd.Context(), publishImage, link)
			if err != nil {
				return err
			}
			defer overCleanup()
			image, thumb = over, path
		}

		if card.URL != "" && !publishAsImage && strings.HasSuffix(strings.ToLower(card.Image), ".webp") {
			fmt.Println("warning: the card image is WebP — LinkedIn's scraper does not accept it, so the card will render without an image; use --image <index> --as-image to post the image itself")
			fmt.Println()
		}

		if publishAsImage && thumb == "" {
			return fmt.Errorf("--as-image needs an image: pass --image <index|url|path> (see `fugupost draft preview %d`)", id)
		}

		fmt.Printf("About to publish draft #%d to your profile (%s):\n\n%s\n\n",
			id, cfg.Visibility, d.Body)
		if publishAsImage {
			fmt.Printf("mode: image post — the image renders, but there is no link card; the link stays in the text\n\n")
		}
		if card.URL != "" {
			fmt.Printf("link card: %s\n  title: %s\n  image: %s", card.URL, card.Title, image.URL)
			if image.Alt != "" {
				fmt.Printf(" (%s)", image.Alt)
			}
			fmt.Print("\n\n")
		}
		if !confirm("Publish now?") {
			return errors.New("aborted — the draft stays approved")
		}

		cl := linkedin.NewClient(provider)
		var postID string
		if publishAsImage {
			postID, err = cl.PostImage(cmd.Context(), cfg.PersonURN, thumb, d.Body, cfg.Visibility)
		} else if card.URL != "" {
			postID, err = cl.PostArticle(cmd.Context(), cfg.PersonURN, d.Body,
				card.URL, card.Title, card.Description, thumb, cfg.Visibility)
		} else {
			postID, err = cl.PostText(cmd.Context(), cfg.PersonURN, d.Body, cfg.Visibility)
		}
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

func init() {
	publishCmd.Flags().StringVar(&publishImage, "image", "",
		"override the card thumbnail: URL, local path, or image index (see draft preview)")
	publishCmd.Flags().BoolVar(&publishAsImage, "as-image", false,
		"post the image as the media (IMAGE share) instead of a link card")
}

func confirm(question string) bool {
	fmt.Printf("%s [y/N] ", question)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	line = strings.ToLower(strings.TrimSpace(line))
	return line == "y" || line == "yes" || line == "s" || line == "sim"
}
