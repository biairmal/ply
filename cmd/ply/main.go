// Command ply composes AI-coding standards into projects.
package main

import (
	"os"

	"github.com/biairmal/ply/internal/cli"
)

// Set at build time with -ldflags "-X main.version=...".
var (
	version = "dev"
	commit  = "dev"
	date    = "dev"
)

func main() {
	if err := cli.NewRootCmd(cli.BuildInfo{Version: version, Commit: commit, Date: date}).Execute(); err != nil {
		os.Exit(1)
	}
}
