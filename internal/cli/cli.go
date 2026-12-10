// Package cli wires command-line flags to the diffbrief packages.
package cli

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"diffbrief/internal/cluster"
	"diffbrief/internal/config"
	"diffbrief/internal/gitx"
	"diffbrief/internal/hook"
	"diffbrief/internal/report"
	"diffbrief/internal/risk"
)

const version = "0.1.0-dev"

const usage = `usage: diffbrief [--repo DIR] --base REF [--head REF] [--history N] [--cochange J]
                  [--config FILE] [--fail-on-risk] [--format text|md|json] [--out FILE]
                  [--hook "CMD ARGS"] [--hook-timeout DURATION]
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
	configPath := flags.String("config", "", "path to the config file (default REPO/.diffbrief.json)")
	failOnRisk := flags.Bool("fail-on-risk", false, "exit with code 1 when any risk flag fires")
	format := flags.String("format", "text", "report format: text, md or json")
	outPath := flags.String("out", "", "write the report to FILE instead of stdout")
	hookCommand := flags.String("hook", "", "command (split on whitespace, no shell) that receives the brief JSON on stdin and adds notes")
	hookTimeout := flags.Duration("hook-timeout", 30*time.Second, "time limit for the --hook command")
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

	hookArgv := strings.Fields(*hookCommand)
	if flagWasSet(flags, "hook") && len(hookArgv) == 0 {
		fmt.Fprintln(stderr, "diffbrief: --hook must not be empty")
		flags.Usage()
		return 2
	}
	if *hookTimeout <= 0 {
		fmt.Fprintln(stderr, "diffbrief: --hook-timeout must be positive")
		flags.Usage()
		return 2
	}

	var writeReport func(io.Writer, report.Brief) error
	switch *format {
	case "text":
		writeReport = func(out io.Writer, brief report.Brief) error { report.WriteText(out, brief); return nil }
	case "md":
		writeReport = func(out io.Writer, brief report.Brief) error { report.WriteMarkdown(out, brief); return nil }
	case "json":
		writeReport = report.WriteJSON
	default:
		fmt.Fprintf(stderr, "diffbrief: unknown --format %q (want text, md or json)\n", *format)
		flags.Usage()
		return 2
	}

	files, err := gitx.ChangedFiles(*repo, *base, *head)
	if err != nil {
		fmt.Fprintln(stderr, "diffbrief:", err)
		return 1
	}
	cfg, err := config.Load(*repo, *configPath)
	if err != nil {
		fmt.Fprintln(stderr, "diffbrief:", err)
		return 1
	}
	threshold := cfg.CochangeThreshold
	if flagWasSet(flags, "cochange") {
		threshold = *coChange
	}
	files, ignored := dropIgnored(cfg, files)
	diffs := map[string]string{}
	for _, file := range files {
		if !risk.NeedsDiffConfig(cfg, file) {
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
	riskFlags := risk.CheckConfig(cfg, files, diffs)
	brief := report.NewBrief(*base+".."+*head, files, cluster.Build(files, history, threshold), riskFlags)
	brief.Totals.Ignored = ignored
	if len(hookArgv) > 0 {
		brief.HookOutput = runHook(*repo, hookArgv, *hookTimeout, brief, stderr)
	}
	if err := emit(stdout, *outPath, brief, writeReport); err != nil {
		fmt.Fprintln(stderr, "diffbrief:", err)
		return 1
	}
	if *failOnRisk && len(riskFlags) > 0 {
		return 1
	}
	return 0
}

func flagWasSet(flags *flag.FlagSet, name string) bool {
	found := false
	flags.Visit(func(set *flag.Flag) {
		if set.Name == name {
			found = true
		}
	})
	return found
}

// runHook feeds the brief as JSON to the hook command. A hook failure is
// only a warning: the brief is still useful without the notes.
func runHook(repo string, argv []string, timeout time.Duration, brief report.Brief, stderr io.Writer) string {
	var input bytes.Buffer
	if err := report.WriteJSON(&input, brief); err != nil {
		fmt.Fprintln(stderr, "diffbrief: warning: hook skipped:", err)
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	output, err := hook.Run(ctx, argv, repo, input.Bytes())
	if err != nil {
		fmt.Fprintln(stderr, "diffbrief: warning:", err)
		return ""
	}
	return output
}

// dropIgnored removes files matching the config's ignore patterns and returns
// how many were removed. A rename is ignored only when its new path is.
func dropIgnored(cfg config.Config, files []gitx.ChangedFile) ([]gitx.ChangedFile, int) {
	kept := make([]gitx.ChangedFile, 0, len(files))
	for _, file := range files {
		if !cfg.Ignored(file.Path) {
			kept = append(kept, file)
		}
	}
	return kept, len(files) - len(kept)
}

// emit renders into memory first so a failed render never leaves a
// truncated file behind.
func emit(stdout io.Writer, outPath string, brief report.Brief, write func(io.Writer, report.Brief) error) error {
	var rendered bytes.Buffer
	if err := write(&rendered, brief); err != nil {
		return err
	}
	if outPath == "" {
		_, err := stdout.Write(rendered.Bytes())
		return err
	}
	return os.WriteFile(outPath, rendered.Bytes(), 0o644)
}
