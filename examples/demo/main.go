// Command demo builds a throwaway git repository from a .history file and
// runs diffbrief against it.
//
// Usage: go run ./examples/demo -history FILE -- <diffbrief args>
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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
	binDir, err := os.MkdirTemp("", "diffbrief-hooks-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "demo:", err)
		return 1
	}
	defer os.RemoveAll(binDir)
	hookArgs, err := buildGoRunHooks(flag.Args(), startDir, binDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "demo:", err)
		return 1
	}
	args := append(hookArgs, "--repo", repoDir)
	return cli.Run(args, os.Stdout, os.Stderr)
}

// buildGoRunHooks replaces a "go run PKG [args]" hook with a prebuilt binary.
// Hooks execute inside the temporary repository, where a relative package path
// does not exist, and diffbrief splits the hook on whitespace, so the hook
// string must not embed the start directory. The binary lives in binDir, whose
// path therefore must not contain whitespace.
func buildGoRunHooks(args []string, startDir, binDir string) ([]string, error) {
	const goRun = "go run "
	rewritten := append([]string(nil), args...)
	built := 0
	for i, arg := range rewritten {
		var hook *string
		prefix := ""
		switch {
		case arg == "--hook" && i+1 < len(rewritten):
			hook = &rewritten[i+1]
		case strings.HasPrefix(arg, "--hook="):
			hook, prefix = &rewritten[i], "--hook="
		}
		if hook == nil || !strings.HasPrefix(strings.TrimPrefix(*hook, prefix), goRun) {
			continue
		}
		fields := strings.Fields(strings.TrimPrefix(*hook, prefix+goRun))
		if len(fields) == 0 {
			return nil, fmt.Errorf("hook %q names no package after go run", *hook)
		}
		binary := filepath.Join(binDir, fmt.Sprintf("hook%d", built))
		if strings.ContainsAny(binary, " \t\n") {
			return nil, fmt.Errorf("temporary directory %q contains whitespace; set TMPDIR to a path without spaces", binDir)
		}
		build := exec.Command("go", "build", "-o", binary, fields[0])
		build.Dir = startDir
		if out, err := build.CombinedOutput(); err != nil {
			return nil, fmt.Errorf("building hook %s: %v\n%s", fields[0], err, out)
		}
		built++
		*hook = prefix + strings.Join(append([]string{binary}, fields[1:]...), " ")
	}
	return rewritten, nil
}
