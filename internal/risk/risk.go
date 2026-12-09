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

// Check applies the risk rules to the changed files. Flags are sorted by rule,
// then path, so output is stable.
func Check(files []gitx.ChangedFile) []Flag {
	var flags []Flag
	flags = append(flags, testDeleted(files)...)
	flags = append(flags, testMissing(files)...)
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
