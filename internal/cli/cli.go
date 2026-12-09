// Package cli wires command-line flags to the diffbrief packages.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"diffbrief/internal/cluster"
	"diffbrief/internal/gitx"
	"diffbrief/internal/risk"
)

const version = "0.1.0-dev"

const usage = `usage: diffbrief [--repo DIR] --base REF [--head REF] [--history N] [--cochange J]
                  [--fail-on-risk]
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
	historyLen := flags.Int("history", 200, "number of commits before base to scan for co-changes")
	coChange := flags.Float64("cochange", 0.5, "minimum co-change Jaccard score in (0, 1] that links two files")
	failOnRisk := flags.Bool("fail-on-risk", false, "exit with code 1 when any risk flag fires")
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

	if *head == "" {
		fmt.Fprintln(stderr, "diffbrief: --head must not be empty")
		flags.Usage()
		return 2
	}

	if *historyLen < 0 {
		fmt.Fprintln(stderr, "diffbrief: --history must not be negative")
		flags.Usage()
		return 2
	}
	if !(*coChange > 0 && *coChange <= 1) {
		fmt.Fprintln(stderr, "diffbrief: --cochange must be greater than 0 and at most 1")
		flags.Usage()
		return 2
	}

	files, err := gitx.ChangedFiles(*repo, *base, *head)
	if err != nil {
		fmt.Fprintln(stderr, "diffbrief:", err)
		return 1
	}
	diffs := map[string]string{}
	for _, file := range files {
		if !risk.NeedsDiff(file) {
			continue
		}
		diff, err := gitx.DiffFile(*repo, *base, *head, file.OldPath, file.Path)
		if err != nil {
			fmt.Fprintln(stderr, "diffbrief:", err)
			return 1
		}
		diffs[file.Path] = diff
	}
	history, err := gitx.LogBefore(*repo, *base, *historyLen)
	if err != nil {
		fmt.Fprintln(stderr, "diffbrief:", err)
		return 1
	}
	riskFlags := risk.Check(files, diffs)
	printSummary(stdout, *base+".."+*head, files, cluster.Build(files, history, *coChange))
	printRiskFlags(stdout, riskFlags)
	if *failOnRisk && len(riskFlags) > 0 {
		return 1
	}
	return 0
}

func printRiskFlags(out io.Writer, riskFlags []risk.Flag) {
	if len(riskFlags) == 0 {
		return
	}
	fmt.Fprintf(out, "\nRisk flags\n")
	for _, flag := range riskFlags {
		fmt.Fprintf(out, "RISK %s %s: %s\n", flag.Rule, flag.Path, flag.Reason)
	}
}

func printSummary(out io.Writer, rangeSpec string, files []gitx.ChangedFile, clusters []cluster.Cluster) {
	var added, deleted int
	for _, file := range files {
		added += file.Added
		deleted += file.Deleted
	}
	fmt.Fprintf(out, "Range: %s\n", rangeSpec)
	fmt.Fprintf(out, "%d files changed (+%d -%d)\n", len(files), added, deleted)
	for i, group := range clusters {
		fmt.Fprintf(out, "\nCluster %d: %s (+%d -%d)\n", i+1, group.Label, group.Added, group.Deleted)
		for _, file := range group.Files {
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
		for _, link := range group.Links {
			fmt.Fprintf(out, "  linked: %s <-> %s (co-changed in %d of %d commits)\n", link.A, link.B, link.Shared, link.Commits)
		}
	}
}
