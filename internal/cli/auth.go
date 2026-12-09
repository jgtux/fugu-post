package cli

import (
	"fmt"
	"time"

	"github.com/jgtux/fugu-post/internal/linkedin"
	"github.com/jgtux/fugu-post/internal/tokencache"
	"github.com/spf13/cobra"
)

// auth runs the authorization-code flow with a local redirect listener and
// caches the resulting token. Tokens are short-lived (~60 days); re-running
// this command is the intended refresh path.
var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Authorize fugupost on LinkedIn and cache the token",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig()
		if err != nil {
			return err
		}
		if err := cfg.ValidateLinkedIn(); err != nil {
			return err
		}

		tok, err := linkedin.StartOAuthFlow(cmd.Context(), cfg.ClientID, cfg.ClientSecret, cfg.RedirectURI)
		if err != nil {
			return err
		}
		if err := tokencache.Save(cfg.TokenFile, tok.AccessToken, tok.ExpiresAt); err != nil {
			return err
		}

		fmt.Printf("Authorized. Token cached until %s.\n", tok.ExpiresAt.Format(time.RFC3339))
		fmt.Println("Next: `fugupost userinfo` to resolve your person URN.")
		return nil
	},
}
