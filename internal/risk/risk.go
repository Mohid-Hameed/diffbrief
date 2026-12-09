// Package risk flags changes in a diff that deserve a closer look.
package risk

import (
	"path"
	"sort"
	"strings"

	"diffbrief/internal/gitx"
)

const (
	RuleTestMissing = "test-missing"
	RuleTestDeleted = "test-deleted"
	RuleNewDep      = "new-dependency"
	RuleCIChanged   = "ci-changed"
	RuleSensitive   = "sensitive-file"
)

// Flag is one risky change. Reason is a short sentence for the reviewer.
type Flag struct {
	Rule   string
	Path   string
	Reason string
}

var sourceExtensions = map[string]bool{
	".go": true, ".py": true, ".ts": true, ".js": true, ".rs": true, ".java": true,
}

// IsTestFile reports whether a path names a test file by convention.
func IsTestFile(filePath string) bool {
	name := path.Base(filePath)
	switch {
	case strings.HasSuffix(name, "_test.go"),
		strings.HasPrefix(name, "test_") && strings.HasSuffix(name, ".py"),
		strings.HasSuffix(name, "_test.py"),
		strings.HasSuffix(name, ".test.ts"),
		strings.HasSuffix(name, ".spec.ts"),
		strings.HasSuffix(name, ".test.js"):
		return true
	}
	return false
}

func isSourceFile(filePath string) bool {
	return sourceExtensions[path.Ext(filePath)] && !IsTestFile(filePath)
}

// Check applies the risk rules to the changed files. diffs maps a path to its
// unified diff with whole-file context (see gitx.DiffFile); only manifests
// need an entry. Flags are sorted by rule, then path, so output is stable.
func Check(files []gitx.ChangedFile, diffs map[string]string) []Flag {
	var flags []Flag
	flags = append(flags, testDeleted(files)...)
	flags = append(flags, testMissing(files)...)
	flags = append(flags, newDependencies(files, diffs)...)
	flags = append(flags, ciChanged(files)...)
	flags = append(flags, sensitiveFiles(files)...)
	sort.SliceStable(flags, func(i, j int) bool {
		if flags[i].Rule != flags[j].Rule {
			return flags[i].Rule < flags[j].Rule
		}
		return flags[i].Path < flags[j].Path
	})
	return flags
}

func testDeleted(files []gitx.ChangedFile) []Flag {
	var flags []Flag
	for _, file := range files {
		if file.Status == "D" && IsTestFile(file.Path) {
			flags = append(flags, Flag{Rule: RuleTestDeleted, Path: file.Path, Reason: "test file deleted"})
		}
	}
	return flags
}

func testMissing(files []gitx.ChangedFile) []Flag {
	// A deleted test is not evidence that the change is covered, so only
	// surviving test files count.
	testDirs := map[string]bool{}
	for _, file := range files {
		if file.Status != "D" && IsTestFile(file.Path) {
			testDirs[path.Dir(file.Path)] = true
		}
	}

	var flags []Flag
	for _, file := range files {
		if !isSourceFile(file.Path) || !editsSource(file.Status) {
			continue
		}
		dir := path.Dir(file.Path)
		if testDirs[dir] || testDirs[path.Join(dir, "tests")] || testDirs[path.Join(path.Dir(dir), "tests")] {
			continue
		}
		place := dir
		if dir == "." {
			place = "the repository root"
		}
		flags = append(flags, Flag{
			Rule:   RuleTestMissing,
			Path:   file.Path,
			Reason: "changed without a test change in " + place,
		})
	}
	return flags
}

func editsSource(status string) bool {
	return status == "A" || status == "M" || status == "R" || status == "C"
}

// NeedsDiff reports whether Check reads the diff of this file.
func NeedsDiff(file gitx.ChangedFile) bool {
	return editsSource(file.Status) && isManifest(file.Path)
}

func newDependencies(files []gitx.ChangedFile, diffs map[string]string) []Flag {
	var flags []Flag
	for _, file := range files {
		if !NeedsDiff(file) {
			continue
		}
		for _, added := range addedRequirements(file.Path, diffs[file.Path]) {
			flags = append(flags, Flag{Rule: RuleNewDep, Path: file.Path, Reason: "new requirement: " + added.line})
		}
	}
	return flags
}

func ciChanged(files []gitx.ChangedFile) []Flag {
	var flags []Flag
	for _, file := range files {
		name := path.Base(file.Path)
		if strings.HasPrefix(file.Path, ".github/workflows/") || strings.HasPrefix(file.Path, ".circleci/") ||
			name == ".gitlab-ci.yml" || name == "Jenkinsfile" {
			flags = append(flags, Flag{Rule: RuleCIChanged, Path: file.Path, Reason: "CI configuration changed"})
		}
	}
	return flags
}

func sensitiveFiles(files []gitx.ChangedFile) []Flag {
	var flags []Flag
	for _, file := range files {
		// Removing a secret-looking file is not the risk this rule looks for.
		if file.Status != "D" && isSensitive(file.Path) {
			flags = append(flags, Flag{Rule: RuleSensitive, Path: file.Path, Reason: "file name suggests secrets or credentials"})
		}
	}
	return flags
}

func isSensitive(filePath string) bool {
	name := strings.ToLower(path.Base(filePath))
	lower := strings.ToLower(filePath)
	switch {
	case name == ".env", strings.HasPrefix(name, ".env."),
		strings.HasSuffix(name, ".pem"), strings.HasSuffix(name, ".key"),
		strings.HasPrefix(name, "id_rsa"),
		strings.Contains(lower, "secret"), strings.Contains(lower, "credentials"):
		return true
	}
	return false
}
