package cli

import (
	"errors"
	"fmt"

	"github.com/jgtux/fugu-post/internal/linkedin"
	"github.com/spf13/cobra"
)

// Both post commands publish immediately — they are the Stage 1 manual path.
// The later draft/review pipeline will be the only way posts happen once it
// exists; these commands exist so the API surface is proven end to end.
var visibility string

func init() {
	postTextCmd.Flags().StringVar(&visibility, "visibility", "",
		"override visibility for this post (PUBLIC or CONNECTIONS)")
	postImageCmd.Flags().StringVar(&visibility, "visibility", "",
		"override visibility for this post (PUBLIC or CONNECTIONS)")
	postLinkCmd.Flags().StringVar(&visibility, "visibility", "",
		"override visibility for this post (PUBLIC or CONNECTIONS)")
}

var postLinkCmd = &cobra.Command{
	Use:   "post-link <url> <commentary>",
	Short: "Publish a post with a link card built from the page's og: tags",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig()
		if err != nil {
			return err
		}
		if err := cfg.ValidateLinkedIn(); err != nil {
			return err
		}
		provider, err := loadToken(cfg)
		if err != nil {
			return err
		}
		if err := requirePersonURN(cfg.PersonURN); err != nil {
			return err
		}

		vis := visibility
		if vis == "" {
			vis = cfg.Visibility
		}

		card, _, thumb, cleanup := prepareLink(cmd.Context(), args[0])
		defer cleanup()
		if card.URL == "" {
			return errors.New("could not read a link card from " + args[0])
		}
		id, err := linkedin.NewClient(provider).PostArticle(cmd.Context(), cfg.PersonURN,
			args[1], card.URL, card.Title, card.Description, thumb, vis)
		if err != nil {
			return err
		}
		fmt.Printf("published. post id: %s\n", id)
		return nil
	},
}

var postTextCmd = &cobra.Command{
	Use:   "post-text <text>",
	Short: "Publish a text-only post now",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig()
		if err != nil {
			return err
		}
		if err := cfg.ValidateLinkedIn(); err != nil {
			return err
		}
		provider, err := loadToken(cfg)
		if err != nil {
			return err
		}
		if err := requirePersonURN(cfg.PersonURN); err != nil {
			return err
		}

		vis := visibility
		if vis == "" {
			vis = cfg.Visibility
		}

		id, err := linkedin.NewClient(provider).PostText(cmd.Context(), cfg.PersonURN, args[0], vis)
		if err != nil {
			return err
		}
		fmt.Printf("published. post id: %s\n", id)
		return nil
	},
}

var postImageCmd = &cobra.Command{
	Use:   "post-image <image> <caption>",
	Short: "Publish a post with one image (webp is converted to png)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig()
		if err != nil {
			return err
		}
		if err := cfg.ValidateLinkedIn(); err != nil {
			return err
		}
		provider, err := loadToken(cfg)
		if err != nil {
			return err
		}
		if err := requirePersonURN(cfg.PersonURN); err != nil {
			return err
		}

		vis := visibility
		if vis == "" {
			vis = cfg.Visibility
		}

		id, err := linkedin.NewClient(provider).PostImage(cmd.Context(), cfg.PersonURN, args[0], args[1], vis)
		if err != nil {
			return err
		}
		fmt.Printf("published. post id: %s\n", id)
		return nil
	},
}

func requirePersonURN(urn string) error {
	if urn == "" {
		return errors.New("person_urn is not set — run `fugupost userinfo` and add it to config.toml")
	}
	return nil
}
