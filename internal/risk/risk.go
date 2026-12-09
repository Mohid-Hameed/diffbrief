// Package risk flags changes in a diff that deserve a closer look.
package risk

import (
	"path"
	"slices"
	"sort"
	"strings"

	"diffbrief/internal/config"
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

var defaults = config.Default()

// IsTestFile reports whether a path names a test file under the default
// patterns.
func IsTestFile(filePath string) bool {
	return isTestFile(defaults, filePath)
}

func isTestFile(cfg config.Config, filePath string) bool {
	return config.MatchAny(cfg.TestPatterns, filePath)
}

func isSourceFile(cfg config.Config, filePath string) bool {
	return slices.Contains(cfg.SourceExtensions, path.Ext(filePath)) && !isTestFile(cfg, filePath)
}

func ruleEnabled(cfg config.Config, rule string) bool {
	return !slices.Contains(cfg.DisableRules, rule)
}

// Check applies the risk rules with the default configuration.
func Check(files []gitx.ChangedFile, diffs map[string]string) []Flag {
	return CheckConfig(defaults, files, diffs)
}

// CheckConfig applies the risk rules the configuration leaves enabled to the
// changed files. diffs maps a path to its unified diff with whole-file context
// (see gitx.DiffFile); only manifests need an entry. Flags are sorted by rule,
// then path, so output is stable.
func CheckConfig(cfg config.Config, files []gitx.ChangedFile, diffs map[string]string) []Flag {
	rules := []struct {
		name  string
		check func() []Flag
	}{
		{RuleTestDeleted, func() []Flag { return testDeleted(cfg, files) }},
		{RuleTestMissing, func() []Flag { return testMissing(cfg, files) }},
		{RuleNewDep, func() []Flag { return newDependencies(cfg, files, diffs) }},
		{RuleCIChanged, func() []Flag { return ciChanged(cfg, files) }},
		{RuleSensitive, func() []Flag { return sensitiveFiles(cfg, files) }},
	}
	var flags []Flag
	for _, rule := range rules {
		if ruleEnabled(cfg, rule.name) {
			flags = append(flags, rule.check()...)
		}
	}
	sort.SliceStable(flags, func(i, j int) bool {
		if flags[i].Rule != flags[j].Rule {
			return flags[i].Rule < flags[j].Rule
		}
		return flags[i].Path < flags[j].Path
	})
	return flags
}

func testDeleted(cfg config.Config, files []gitx.ChangedFile) []Flag {
	var flags []Flag
	for _, file := range files {
		if file.Status == "D" && isTestFile(cfg, file.Path) {
			flags = append(flags, Flag{Rule: RuleTestDeleted, Path: file.Path, Reason: "test file deleted"})
		}
	}
	return flags
}

func testMissing(cfg config.Config, files []gitx.ChangedFile) []Flag {
	// A deleted test is not evidence that the change is covered, so only
	// surviving test files count.
	testDirs := map[string]bool{}
	for _, file := range files {
		if file.Status != "D" && isTestFile(cfg, file.Path) {
			testDirs[path.Dir(file.Path)] = true
		}
	}

	var flags []Flag
	for _, file := range files {
		if !isSourceFile(cfg, file.Path) || !editsSource(file.Status) {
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
	return NeedsDiffConfig(defaults, file)
}

// NeedsDiffConfig reports whether CheckConfig reads the diff of this file.
func NeedsDiffConfig(cfg config.Config, file gitx.ChangedFile) bool {
	return ruleEnabled(cfg, RuleNewDep) && editsSource(file.Status) && isManifest(cfg, file.Path)
}

func newDependencies(cfg config.Config, files []gitx.ChangedFile, diffs map[string]string) []Flag {
	var flags []Flag
	for _, file := range files {
		if !NeedsDiffConfig(cfg, file) {
			continue
		}
		for _, added := range addedRequirements(file.Path, diffs[file.Path]) {
			flags = append(flags, Flag{Rule: RuleNewDep, Path: file.Path, Reason: "new requirement: " + added.line})
		}
	}
	return flags
}

func ciChanged(cfg config.Config, files []gitx.ChangedFile) []Flag {
	var flags []Flag
	for _, file := range files {
		if config.MatchAny(cfg.CI, file.Path) {
			flags = append(flags, Flag{Rule: RuleCIChanged, Path: file.Path, Reason: "CI configuration changed"})
		}
	}
	return flags
}

func sensitiveFiles(cfg config.Config, files []gitx.ChangedFile) []Flag {
	lowerPatterns := make([]string, len(cfg.Sensitive))
	for index, pattern := range cfg.Sensitive {
		lowerPatterns[index] = strings.ToLower(pattern)
	}
	var flags []Flag
	for _, file := range files {
		// Removing a secret-looking file is not the risk this rule looks for.
		// Names are compared in lower case because "Secrets.yaml" and
		// "SERVER.PEM" are as suspicious as their lower-case forms.
		if file.Status != "D" && config.MatchAny(lowerPatterns, strings.ToLower(file.Path)) {
			flags = append(flags, Flag{Rule: RuleSensitive, Path: file.Path, Reason: "file name suggests secrets or credentials"})
		}
	}
	return flags
}
