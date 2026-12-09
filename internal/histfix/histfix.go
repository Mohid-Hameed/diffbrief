// Package histfix builds real git repositories from plain-text .history
// files so tests and demos do not need committed nested .git directories.
package histfix

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// File is a file written by a commit.
type File struct {
	Path    string
	Content string
}

// Commit is one commit in a history. Tags point at this commit.
type Commit struct {
	Message string
	Writes  []File
	Deletes []string
	Tags    []string
}

// History is an ordered list of commits, oldest first.
type History struct {
	Commits []Commit
}

var headerLine = regexp.MustCompile(`^-- (commit|file|delete|tag): (.+) --$`)

// firstCommitTime is fixed so that commit hashes are reproducible.
var firstCommitTime = time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)

// Parse reads the .history format: sections introduced by lines such as
// "-- commit: message --", "-- file: path --" (content follows until the
// next header), "-- delete: path --" and "-- tag: name --".
func Parse(r io.Reader) (History, error) {
	var history History
	var content strings.Builder
	var currentFile *File

	flushFile := func() {
		if currentFile == nil {
			return
		}
		currentFile.Content = content.String()
		last := &history.Commits[len(history.Commits)-1]
		last.Writes = append(last.Writes, *currentFile)
		currentFile = nil
		content.Reset()
	}

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()
		match := headerLine.FindStringSubmatch(line)
		if match == nil {
			if currentFile != nil {
				content.WriteString(line)
				content.WriteByte('\n')
			} else if strings.TrimSpace(line) != "" {
				return History{}, fmt.Errorf("line %d: text outside a file section: %q", lineNumber, line)
			}
			continue
		}
		flushFile()
		kind, arg := match[1], match[2]
		if kind == "commit" {
			history.Commits = append(history.Commits, Commit{Message: arg})
			continue
		}
		if len(history.Commits) == 0 {
			return History{}, fmt.Errorf("line %d: %q section before any commit", lineNumber, kind)
		}
		last := &history.Commits[len(history.Commits)-1]
		switch kind {
		case "file":
			if err := checkRelativePath(arg); err != nil {
				return History{}, fmt.Errorf("line %d: %w", lineNumber, err)
			}
			currentFile = &File{Path: arg}
		case "delete":
			if err := checkRelativePath(arg); err != nil {
				return History{}, fmt.Errorf("line %d: %w", lineNumber, err)
			}
			last.Deletes = append(last.Deletes, arg)
		case "tag":
			last.Tags = append(last.Tags, arg)
		}
	}
	if err := scanner.Err(); err != nil {
		return History{}, fmt.Errorf("reading history: %w", err)
	}
	flushFile()
	if len(history.Commits) == 0 {
		return History{}, fmt.Errorf("history has no commits")
	}
	return history, nil
}

// ParseFile parses the .history file at path.
func ParseFile(path string) (History, error) {
	file, err := os.Open(path)
	if err != nil {
		return History{}, err
	}
	defer file.Close()
	history, err := Parse(file)
	if err != nil {
		return History{}, fmt.Errorf("%s: %w", path, err)
	}
	return history, nil
}

// Build initialises a git repository in dir (which must exist) and replays
// the history into it. Commit times increase by one minute per commit.
func Build(dir string, history History) error {
	if err := runGit(dir, firstCommitTime, "init", "-q", "-b", "main"); err != nil {
		return err
	}
	for index, commit := range history.Commits {
		when := firstCommitTime.Add(time.Duration(index) * time.Minute)
		if err := applyCommit(dir, commit, when); err != nil {
			return fmt.Errorf("commit %d (%q): %w", index+1, commit.Message, err)
		}
	}
	return nil
}

func applyCommit(dir string, commit Commit, when time.Time) error {
	for _, file := range commit.Writes {
		target := filepath.Join(dir, filepath.FromSlash(file.Path))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, []byte(file.Content), 0o644); err != nil {
			return err
		}
	}
	for _, path := range commit.Deletes {
		if err := os.Remove(filepath.Join(dir, filepath.FromSlash(path))); err != nil {
			return fmt.Errorf("delete %s: %w", path, err)
		}
	}
	if err := runGit(dir, when, "add", "-A"); err != nil {
		return err
	}
	if err := runGit(dir, when, "commit", "-q", "-m", commit.Message); err != nil {
		return err
	}
	for _, tag := range commit.Tags {
		if err := runGit(dir, when, "tag", tag); err != nil {
			return err
		}
	}
	return nil
}

func checkRelativePath(path string) error {
	cleaned := filepath.ToSlash(filepath.Clean(path))
	if filepath.IsAbs(path) || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return fmt.Errorf("path %q must stay inside the repository", path)
	}
	return nil
}

func runGit(dir string, when time.Time, args ...string) error {
	fullArgs := append([]string{"-c", "user.name=fixture", "-c", "user.email=fixture@example.invalid"}, args...)
	cmd := exec.Command("git", fullArgs...)
	cmd.Dir = dir
	stamp := when.Format(time.RFC3339)
	// GIT_CONFIG_GLOBAL and GIT_CONFIG_NOSYSTEM keep the host's git config
	// (signing, hooks, default branch) from changing the fixture.
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_GLOBAL="+os.DevNull,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_DATE="+stamp,
		"GIT_COMMITTER_DATE="+stamp,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(output)))
	}
	return nil
}
