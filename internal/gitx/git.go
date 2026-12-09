// Package gitx runs the local git CLI and parses its diff output.
package gitx

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Run executes git in repo and returns its standard output. On failure the
// error carries the command line and git's own stderr message.
func Run(repo string, args ...string) (string, error) {
	fullArgs := append([]string{"-C", repo}, args...)
	cmd := exec.Command("git", fullArgs...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		command := "git " + strings.Join(args, " ")
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return "", fmt.Errorf("%s (in %s): %w: %s", command, repo, err, strings.TrimSpace(stderr.String()))
		}
		return "", fmt.Errorf("%s (in %s): %w", command, repo, err)
	}
	return stdout.String(), nil
}

// ChangedFiles returns the files changed between base and head, with
// renames detected, ordered by path as git reports them.
func ChangedFiles(repo, base, head string) ([]ChangedFile, error) {
	// A leading dash would be parsed by git as an option such as --output=FILE.
	for _, ref := range []string{base, head} {
		if strings.HasPrefix(ref, "-") {
			return nil, fmt.Errorf("invalid ref %q: must not start with '-'", ref)
		}
	}
	// Three dots diff against the merge-base, so commits that landed on base
	// after the branch point are not shown as reverted by the branch.
	rangeSpec := base + "..." + head
	// --no-ext-diff and --no-color keep user config from altering the output;
	// -z avoids path quoting and the brace notation numstat uses for renames.
	statusOutput, err := Run(repo, "diff", "--no-ext-diff", "--no-color", "-z", "--name-status", "-M", rangeSpec)
	if err != nil {
		return nil, err
	}
	numstatOutput, err := Run(repo, "diff", "--no-ext-diff", "--no-color", "-z", "--numstat", "-M", rangeSpec)
	if err != nil {
		return nil, err
	}
	files, err := ParseNameStatus(statusOutput)
	if err != nil {
		return nil, err
	}
	counts, err := ParseNumstat(numstatOutput)
	if err != nil {
		return nil, err
	}
	countsByPath := make(map[string]ChangedFile, len(counts))
	for _, count := range counts {
		countsByPath[count.Path] = count
	}
	for index := range files {
		count, ok := countsByPath[files[index].Path]
		if !ok {
			return nil, fmt.Errorf("git reported %s in --name-status but not in --numstat", files[index].Path)
		}
		files[index].Added = count.Added
		files[index].Deleted = count.Deleted
		files[index].Binary = count.Binary
	}
	return files, nil
}
