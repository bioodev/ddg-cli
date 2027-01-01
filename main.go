// Command ddg-cli searches DuckDuckGo from the terminal.
//
// The logic lives in internal/cli (flags, output, exit codes) and
// internal/search (requests, pagination, parsing and filters).
package main

import (
	"os"

	"github.com/bioodev/ddg-cli/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
