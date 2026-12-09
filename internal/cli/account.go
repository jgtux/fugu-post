package cli

import (
	"fmt"

	"github.com/jgtux/fugu-post/internal/linkedin"
	"github.com/spf13/cobra"
)

// userinfo resolves the authenticated member and prints the person URN to
// paste into config.toml. It runs once per machine, so the output is the
// instruction, not just data.
var userinfoCmd = &cobra.Command{
	Use:   "userinfo",
	Short: "Print your identity (person URN) for config.toml",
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

		ui, err := linkedin.NewClient(provider).UserInfo(cmd.Context())
		if err != nil {
			return err
		}

		fmt.Printf("name: %s\n\n", ui.Name)
		fmt.Println("Add this to config.toml:")
		fmt.Printf("  person_urn = \"%s\"\n", ui.PersonURN())
		return nil
	},
}
