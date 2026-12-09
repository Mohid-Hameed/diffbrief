// Package cli wires command-line flags to the diffbrief packages.
package cli

import (
	"fmt"
	"io"
)

const version = "0.1.0-dev"

const usage = `usage: diffbrief [--version] <base>..<head>

Turn a git range into a short review brief.
`

// Run executes diffbrief with args and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	for _, arg := range args {
		if arg == "--version" {
			fmt.Fprintf(stdout, "diffbrief %s\n", version)
			return 0
		}
	}
	fmt.Fprint(stderr, usage)
	return 2
}
