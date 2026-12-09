// Command demo builds a throwaway git repository from a .history file and
// runs diffbrief against it.
//
// Usage: go run ./examples/demo -history FILE -- <diffbrief args>
package main

import (
	"flag"
	"fmt"
	"os"

	"diffbrief/internal/cli"
	"diffbrief/internal/histfix"
)

func main() {
	os.Exit(run())
}

// run is separate from main so the deferred temp-dir removal runs before exit.
func run() int {
	historyPath := flag.String("history", "", "path to a .history file (required)")
	flag.Parse()
	if *historyPath == "" {
		fmt.Fprintln(os.Stderr, "demo: -history is required")
		return 2
	}
	history, err := histfix.ParseFile(*historyPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "demo:", err)
		return 1
	}
	repoDir, err := os.MkdirTemp("", "diffbrief-demo-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "demo:", err)
		return 1
	}
	defer os.RemoveAll(repoDir)
	if err := histfix.Build(repoDir, history); err != nil {
		fmt.Fprintln(os.Stderr, "demo:", err)
		return 1
	}
	args := append(flag.Args(), "--repo", repoDir)
	return cli.Run(args, os.Stdout, os.Stderr)
}
