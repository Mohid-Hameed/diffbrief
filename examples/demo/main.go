// Command demo builds a throwaway git repository from a .history file and
// runs diffbrief against it.
//
// Usage: go run ./examples/demo -history FILE -- <diffbrief args>
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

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
	startDir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "demo:", err)
		return 1
	}
	args := append(anchorGoRunHooks(flag.Args(), startDir), "--repo", repoDir)
	return cli.Run(args, os.Stdout, os.Stderr)
}

// anchorGoRunHooks rewrites a "go run PKG" hook to "go -C dir run PKG". Hooks
// execute inside the temporary repository, where a relative package path such
// as ./examples/hooks/countfiles does not exist.
func anchorGoRunHooks(args []string, dir string) []string {
	const goRun = "go run "
	anchored := append([]string(nil), args...)
	for i, arg := range anchored {
		switch {
		case arg == "--hook" && i+1 < len(anchored) && strings.HasPrefix(anchored[i+1], goRun):
			anchored[i+1] = "go -C " + dir + " run " + strings.TrimPrefix(anchored[i+1], goRun)
		case strings.HasPrefix(arg, "--hook=go run "):
			anchored[i] = "--hook=go -C " + dir + " run " + strings.TrimPrefix(arg, "--hook="+goRun)
		}
	}
	return anchored
}
