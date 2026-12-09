// Package gitx runs the local git CLI and parses its diff output.
package gitx

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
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
	if err := rejectOptionLikeRefs(base, head); err != nil {
		return nil, err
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

// DiffFile returns the unified diff of one file between the merge-base of
// base and head, and head. The diff carries the whole file as context so
// parsers can tell which section of a manifest a changed line sits in.
// For a renamed or copied file, oldPath must be the source path: git can only
// pair the two sides when both paths are in the pathspec, otherwise the whole
// file shows up as added. oldPath is empty for other statuses.
func DiffFile(repo, base, head, oldPath, path string) (string, error) {
	if err := rejectOptionLikeRefs(base, head); err != nil {
		return "", err
	}
	// --literal-pathspecs stops names such as ":(top)x" or "*.go" being
	// treated as pathspec magic.
	args := []string{"--literal-pathspecs", "diff", "--no-ext-diff", "--no-color",
		"-M", "-C", "--unified=1000000", base + "..." + head, "--"}
	if oldPath != "" && oldPath != path {
		args = append(args, oldPath)
	}
	args = append(args, path)
	return Run(repo, args...)
}

// LogBefore returns up to n commits reachable from base, newest first,
// with the files each one touched. It is the history that precedes a range.
func LogBefore(repo, base string, n int) ([]Commit, error) {
	if n < 0 {
		return nil, fmt.Errorf("history length %d: must not be negative", n)
	}
	if err := rejectOptionLikeRefs(base); err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, nil
	}
	// -z prints paths verbatim; without it git quotes names containing quotes,
	// backslashes or control characters, and they would never match the paths
	// from ChangedFiles.
	output, err := Run(repo, "log", "--no-color", "-z", "--name-only",
		"--format="+LogFormat, "-n", strconv.Itoa(n), base, "--")
	if err != nil {
		return nil, err
	}
	return ParseLog(output)
}

// rejectOptionLikeRefs refuses refs git would parse as options such as --output=FILE.
func rejectOptionLikeRefs(refs ...string) error {
	for _, ref := range refs {
		if strings.HasPrefix(ref, "-") {
			return fmt.Errorf("invalid ref %q: must not start with '-'", ref)
		}
	}
	return nil
}
