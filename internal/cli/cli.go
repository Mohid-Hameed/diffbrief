// Package cli wires command-line flags to the diffbrief packages.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"diffbrief/internal/gitx"
)

const version = "0.1.0-dev"

const usage = `usage: diffbrief [--repo DIR] --base REF [--head REF]
       diffbrief --version

Turn a git range into a short review brief.

`

// Run executes diffbrief with args and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("diffbrief", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprint(stderr, usage)
		flags.PrintDefaults()
	}
	repo := flags.String("repo", ".", "path to the git repository")
	base := flags.String("base", "", "base ref of the range (required)")
	head := flags.String("head", "HEAD", "head ref of the range")
	showVersion := flags.Bool("version", false, "print the version and exit")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *showVersion {
		fmt.Fprintf(stdout, "diffbrief %s\n", version)
		return 0
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(stderr, "diffbrief: unexpected argument %q\n", flags.Arg(0))
		flags.Usage()
		return 2
	}
	if *base == "" {
		fmt.Fprintln(stderr, "diffbrief: --base is required")
		flags.Usage()
		return 2
	}

	files, err := gitx.ChangedFiles(*repo, *base, *head)
	if err != nil {
		fmt.Fprintln(stderr, "diffbrief:", err)
		return 1
	}
	printSummary(stdout, *base+".."+*head, files)
	return 0
}

func printSummary(out io.Writer, rangeSpec string, files []gitx.ChangedFile) {
	var added, deleted int
	for _, file := range files {
		added += file.Added
		deleted += file.Deleted
	}
	fmt.Fprintf(out, "Range: %s\n", rangeSpec)
	fmt.Fprintf(out, "%d files changed (+%d -%d)\n", len(files), added, deleted)
	for _, file := range files {
		path := file.Path
		if file.OldPath != "" {
			path = file.OldPath + " -> " + file.Path
		}
		counts := fmt.Sprintf("+%d -%d", file.Added, file.Deleted)
		if file.Binary {
			counts = "binary"
		}
		fmt.Fprintf(out, "  %s  %s  %s\n", file.Status, path, counts)
	}
}
