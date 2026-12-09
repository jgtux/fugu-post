// Command fugupost is the CLI entry point. All logic lives in internal/cli
// so it can be tested without a terminal.
package main

import "github.com/jgtux/fugu-post/internal/cli"

func main() {
	cli.Execute()
}
