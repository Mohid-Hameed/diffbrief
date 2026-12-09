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

// ParseNumstat parses `git diff --numstat -z -M` output. Status is not
// available in this format, so it is left empty; OldPath is set for renames.
func ParseNumstat(output string) ([]ChangedFile, error) {
	var files []ChangedFile
	tokens := splitNul(output)
	for index := 0; index < len(tokens); index++ {
		record := tokens[index]
		fields := strings.SplitN(record, "\t", 3)
		if len(fields) != 3 {
			return nil, fmt.Errorf("numstat record %q: want added, deleted and path separated by tabs", record)
		}
		file := ChangedFile{}
		if fields[0] == "-" && fields[1] == "-" {
			file.Binary = true
		} else {
			var err error
			if file.Added, err = strconv.Atoi(fields[0]); err != nil {
				return nil, fmt.Errorf("numstat record %q: bad added count: %w", record, err)
			}
			if file.Deleted, err = strconv.Atoi(fields[1]); err != nil {
				return nil, fmt.Errorf("numstat record %q: bad deleted count: %w", record, err)
			}
		}
		if fields[2] != "" {
			file.Path = fields[2]
		} else {
			// With -z a rename has an empty path field, followed by the old
			// and new paths as separate NUL-terminated records.
			if index+2 >= len(tokens) {
				return nil, fmt.Errorf("numstat record %q: rename is missing its old and new paths", record)
			}
			file.OldPath, file.Path = tokens[index+1], tokens[index+2]
			index += 2
		}
		files = append(files, file)
	}
	return files, nil
}

// ParseNameStatus parses `git diff --name-status -z -M` output. Rename and
// copy scores (R100) are dropped, keeping only the status letter.
func ParseNameStatus(output string) ([]ChangedFile, error) {
	var files []ChangedFile
	tokens := splitNul(output)
	for index := 0; index < len(tokens); {
		status := tokens[index]
		if status == "" {
			return nil, fmt.Errorf("name-status output: empty status at record %d", index)
		}
		file := ChangedFile{Status: status[:1]}
		pathCount := 1
		if file.Status == "R" || file.Status == "C" {
			pathCount = 2
		}
		if index+pathCount >= len(tokens) {
			return nil, fmt.Errorf("name-status status %q: missing path", status)
		}
		if pathCount == 2 {
			file.OldPath, file.Path = tokens[index+1], tokens[index+2]
		} else {
			file.Path = tokens[index+1]
		}
		index += pathCount + 1
		files = append(files, file)
	}
	return files, nil
}

// Commit is one entry of `git log --name-only`: its hash, subject line and
// the paths it touched. Merge commits list no files.
type Commit struct {
	Hash    string
	Subject string
	Files   []string
}

// logHeaderMark starts the hash of each commit in the log format. NUL
// separates every record under -z, so paths and headers can only be told
// apart by content; a control byte no real path starts with serves as the marker.
const logHeaderMark = "\x01"

// LogFormat is the --format value ParseLog expects, to be used with
// `git log -z --name-only`.
const LogFormat = logHeaderMark + "%H%x00%s"

// ParseLog parses `git log -z --name-only --format=LogFormat` output. Records
// are NUL-separated, so paths with quotes, tabs or newlines arrive verbatim.
// A record starting with the header mark is a commit hash followed by its
// subject; the other non-empty records are paths of the current commit.
func ParseLog(output string) ([]Commit, error) {
	var commits []Commit
	tokens := strings.Split(output, "\x00")
	// git prints a newline between the subject and the first path.
	stripNewline := false
	for index := 0; index < len(tokens); index++ {
		token := strings.TrimPrefix(tokens[index], "\n"+logHeaderMark)
		if token != tokens[index] {
			token = logHeaderMark + token
		}
		if hash, isHeader := strings.CutPrefix(token, logHeaderMark); isHeader {
			if hash == "" {
				return nil, fmt.Errorf("log record %q: missing commit hash", token)
			}
			subject := ""
			if index+1 < len(tokens) {
				index++
				subject = strings.TrimRight(tokens[index], "\n")
			}
			commits = append(commits, Commit{Hash: hash, Subject: subject})
			stripNewline = true
			continue
		}
		if stripNewline {
			token = strings.TrimPrefix(token, "\n")
			stripNewline = false
		}
		if token == "" {
			continue
		}
		if len(commits) == 0 {
			return nil, fmt.Errorf("log output: path %q appears before any commit header", token)
		}
		last := &commits[len(commits)-1]
		last.Files = append(last.Files, token)
	}
	return commits, nil
}

// splitNul splits NUL-terminated git output into its records.
func splitNul(output string) []string {
	if output == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(output, "\x00"), "\x00")
}
