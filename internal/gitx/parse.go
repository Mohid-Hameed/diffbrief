package gitx

import (
	"fmt"
	"strconv"
	"strings"
)

// ChangedFile is one file in a diff. For renames and copies Path is the new
// path and OldPath the original; otherwise OldPath is empty. Status is the
// single git status letter (A, M, D, R, C, T). Binary files have no line
// counts, so Added and Deleted are zero and Binary is set.
type ChangedFile struct {
	Path    string
	OldPath string
	Status  string
	Added   int
	Deleted int
	Binary  bool
}

// Commit is one commit and the files it touched.
type Commit struct {
	Hash    string
	Subject string
	Files   []string
}

// ParseNumstat parses `git diff --numstat -M` output. Status is not
// available in this format, so it is left empty; OldPath is set for renames.
func ParseNumstat(output string) ([]ChangedFile, error) {
	var files []ChangedFile
	for _, line := range splitLines(output) {
		fields := strings.SplitN(line, "\t", 3)
		if len(fields) != 3 {
			return nil, fmt.Errorf("numstat line %q: want added, deleted and path separated by tabs", line)
		}
		file := ChangedFile{}
		if fields[0] == "-" && fields[1] == "-" {
			file.Binary = true
		} else {
			var err error
			if file.Added, err = strconv.Atoi(fields[0]); err != nil {
				return nil, fmt.Errorf("numstat line %q: bad added count: %w", line, err)
			}
			if file.Deleted, err = strconv.Atoi(fields[1]); err != nil {
				return nil, fmt.Errorf("numstat line %q: bad deleted count: %w", line, err)
			}
		}
		file.OldPath, file.Path = expandRenamePath(fields[2])
		files = append(files, file)
	}
	return files, nil
}

// ParseNameStatus parses `git diff --name-status -M` output. Rename and copy
// scores (R100) are dropped, keeping only the status letter.
func ParseNameStatus(output string) ([]ChangedFile, error) {
	var files []ChangedFile
	for _, line := range splitLines(output) {
		fields := strings.Split(line, "\t")
		status := fields[0]
		if status == "" {
			return nil, fmt.Errorf("name-status line %q: missing status", line)
		}
		file := ChangedFile{Status: status[:1]}
		switch file.Status {
		case "R", "C":
			if len(fields) != 3 {
				return nil, fmt.Errorf("name-status line %q: %s needs old and new paths", line, status)
			}
			file.OldPath, file.Path = fields[1], fields[2]
		default:
			if len(fields) != 2 {
				return nil, fmt.Errorf("name-status line %q: want status and one path", line)
			}
			file.Path = fields[1]
		}
		files = append(files, file)
	}
	return files, nil
}

func splitLines(output string) []string {
	var lines []string
	for _, line := range strings.Split(output, "\n") {
		if line = strings.TrimSuffix(line, "\r"); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// expandRenamePath turns numstat's compact rename notation, such as
// "src/{old => new}/main.go" or "old.go => new.go", into old and new paths.
// For a path that is not a rename it returns an empty old path.
func expandRenamePath(spec string) (oldPath, newPath string) {
	open := strings.Index(spec, "{")
	closing := strings.Index(spec, "}")
	if open >= 0 && closing > open {
		inside := spec[open+1 : closing]
		if before, after, found := strings.Cut(inside, " => "); found {
			prefix, suffix := spec[:open], spec[closing+1:]
			return joinRenameParts(prefix, before, suffix), joinRenameParts(prefix, after, suffix)
		}
	}
	if before, after, found := strings.Cut(spec, " => "); found {
		return before, after
	}
	return "", spec
}

// joinRenameParts rebuilds a path from the pieces around "{a => b}". When
// the chosen side is empty, the slash that followed it is dropped so the
// result has neither a leading nor a doubled slash.
func joinRenameParts(prefix, middle, suffix string) string {
	if middle == "" {
		suffix = strings.TrimPrefix(suffix, "/")
	}
	return prefix + middle + suffix
}
