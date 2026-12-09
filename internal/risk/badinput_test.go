package risk

import (
	"testing"

	"diffbrief/internal/gitx"
)

func TestNewDependencyMalformedDiffsDoNotFlag(t *testing.T) {
	diffs := []string{
		"",
		"@@",
		"@@ -1 +1 @@",
		"garbage without hunk\n+left-pad\n",
		"@@ -1,2 +1,2 @@\n\\ No newline at end of file\n",
		"@@ -1,2 +1,2 @@\n\n\n",
	}
	for _, name := range []string{"go.mod", "package.json", "requirements.txt", "pyproject.toml", "Cargo.toml"} {
		for _, diff := range diffs {
			files := []gitx.ChangedFile{{Path: name, Status: "M"}}
			if flags := CheckConfig(defaults, files, map[string]string{name: diff}); len(flags) != 0 {
				t.Errorf("%s with diff %q produced %v", name, diff, flags)
			}
		}
	}
}

func TestNewDependencyIgnoresUnmergedManifest(t *testing.T) {
	diff := "@@ -0,0 +1 @@\n+requests\n"
	files := []gitx.ChangedFile{{Path: "requirements.txt", Status: "U"}}
	if flags := flagsFor(RuleNewDep, CheckConfig(defaults, files, map[string]string{"requirements.txt": diff})); len(flags) != 0 {
		t.Errorf("unmerged status produced %v", flags)
	}
}

func TestNewDependencyGoModRequireWithTrailingComment(t *testing.T) {
	diff := "@@ -1,3 +1,4 @@\n module m\n require (\n+\tgithub.com/a/b v1.0.0 // indirect\n )\n"
	files := []gitx.ChangedFile{{Path: "go.mod", Status: "M"}}
	got := flagsFor(RuleNewDep, CheckConfig(defaults, files, map[string]string{"go.mod": diff}))
	if len(got) != 1 {
		t.Fatalf("flags = %v", got)
	}
}

func TestNewDependencyRequirementsOptionsAndCommentsAreNotDependencies(t *testing.T) {
	diff := "@@ -0,0 +1,4 @@\n+# comment\n+-r base.txt\n+--index-url https://x\n+   \n"
	files := []gitx.ChangedFile{{Path: "requirements.txt", Status: "A"}}
	if flags := CheckConfig(defaults, files, map[string]string{"requirements.txt": diff}); len(flags) != 0 {
		t.Errorf("flags = %v", flags)
	}
}

func TestCheckOddPathsDoNotPanic(t *testing.T) {
	files := []gitx.ChangedFile{{Path: "", Status: "M"}, {Path: ".", Status: "A"}, {Path: "/", Status: "D"}}
	CheckConfig(defaults, files, nil)
}
