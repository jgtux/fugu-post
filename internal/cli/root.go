// Package cli wires the command tree. Commands stay thin — load config,
// build the LinkedIn client, delegate — so all real logic lives in internal
// packages that are testable without a terminal.
package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/jgtux/fugu-post/internal/config"
	"github.com/jgtux/fugu-post/internal/linkedin"
	"github.com/jgtux/fugu-post/internal/tokencache"
	"github.com/spf13/cobra"
)

var cfgPath string

var rootCmd = &cobra.Command{
	Use:           "fugupost",
	Short:         "Publish to LinkedIn on your own terms: draft first, review, then post.",
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute runs the tree and translates errors into exit codes. Errors keep
// their wrapping chain, so sentinel checks upstream still work.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "fugupost:", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgPath, "config", "",
		"config file (default $FUGUPOST_CONFIG or ~/.config/fugupost/config.toml)")
	rootCmd.AddCommand(authCmd, userinfoCmd, postTextCmd, postImageCmd, postLinkCmd, publishCmd)
}

func loadConfig() (config.Config, error) {
	return config.Load(cfgPath)
}

// loadToken turns the cached token into the client's token provider, failing
// early with the re-auth hint when absent or expired. A dead token should
// stop a post attempt before LinkedIn sees a doomed request.
func loadToken(cfg config.Config) (linkedin.TokenProvider, error) {
	tok, err := tokencache.Load(cfg.TokenFile)
	if err != nil {
		return nil, err
	}
	if !tok.Valid(time.Now()) {
		return nil, fmt.Errorf("token expired — run `fugupost auth`")
	}
	return func() (string, error) { return tok.AccessToken, nil }, nil
}
