package cli

import (
	"fmt"
	"os"

	"github.com/jgtux/fugu-post/internal/corpus"
	"github.com/spf13/cobra"
)

// corpus builds the voice reference from João's past posts. The draft LLM
// reads these files as few-shot examples; the import never rewrites text.
var corpusCmd = &cobra.Command{
	Use:   "corpus",
	Short: "Manage the voice corpus built from past LinkedIn posts",
}

var corpusOut string

var corpusImportCmd = &cobra.Command{
	Use:   "import <Shares.csv>",
	Short: "Convert a LinkedIn data-export Shares.csv into corpus markdown files",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		f, err := os.Open(args[0])
		if err != nil {
			return fmt.Errorf("opening %s: %w", args[0], err)
		}
		defer f.Close()

		posts, skipped, err := corpus.ParseSharesCSV(f)
		if err != nil {
			return err
		}

		written, err := corpus.WriteCorpus(posts, corpusOut)
		if err != nil {
			return err
		}

		fmt.Printf("imported %d posts to %s (%d skipped: reshares without commentary)\n",
			written, corpusOut, skipped)
		return nil
	},
}

func init() {
	corpusImportCmd.Flags().StringVar(&corpusOut, "out", "corpus/posts",
		"directory that receives one markdown file per post")
	corpusCmd.AddCommand(corpusImportCmd)
	rootCmd.AddCommand(corpusCmd)
}
