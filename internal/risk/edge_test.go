package risk

import (
	"strings"
	"testing"

	"diffbrief/internal/gitx"
)

func flagsFor(rule string, flags []Flag) []Flag {
	var matching []Flag
	for _, flag := range flags {
		if flag.Rule == rule {
			matching = append(matching, flag)
		}
	}
	return matching
}

func TestCheckEmptyInputsYieldNoFlags(t *testing.T) {
	if flags := CheckConfig(defaults, nil, nil); len(flags) != 0 {
		t.Fatalf("CheckConfig(nil, nil) =%v", flags)
	}
	manifest := []gitx.ChangedFile{{Path: "go.mod", Status: "M"}}
	if flags := CheckConfig(defaults, manifest, nil); len(flags) != 0 {
		t.Fatalf("manifest without diff produced %v", flags)
	}
}

func TestTestMissingWithSpacesAndUnicodeDirectories(t *testing.T) {
	files := []gitx.ChangedFile{
		{Path: "my dir/日本/a.go", Status: "M"},
		{Path: "my dir/日本/a_test.go", Status: "M"},
		{Path: "café lib/b.py", Status: "A"},
	}
	got := flagsFor(RuleTestMissing, CheckConfig(defaults, files, nil))
	if len(got) != 1 || got[0].Path != "café lib/b.py" {
		t.Fatalf("flags = %v, want only café lib/b.py", got)
	}
	if !strings.HasSuffix(got[0].Reason, "in café lib") {
		t.Errorf("reason = %q", got[0].Reason)
	}
}

func TestTestMissingSiblingTestsDirectory(t *testing.T) {
	files := []gitx.ChangedFile{
		{Path: "pkg/sub/mod.py", Status: "M"},
		{Path: "pkg/tests/test_mod.py", Status: "M"},
		{Path: "x/other/mod.py", Status: "M"},
	}
	got := flagsFor(RuleTestMissing, CheckConfig(defaults, files, nil))
	if len(got) != 1 || got[0].Path != "x/other/mod.py" {
		t.Fatalf("flags = %v, want only x/other/mod.py", got)
	}
}

func TestDeletedTestDoesNotCoverSourceChange(t *testing.T) {
	files := []gitx.ChangedFile{
		{Path: "svc/a.go", Status: "M"},
		{Path: "svc/a_test.go", Status: "D"},
	}
	flags := CheckConfig(defaults, files, nil)
	if len(flagsFor(RuleTestMissing, flags)) != 1 || len(flagsFor(RuleTestDeleted, flags)) != 1 {
		t.Fatalf("flags = %v, want one test-missing and one test-deleted", flags)
	}
}

func TestFlagsSortedByRuleThenPathBytewise(t *testing.T) {
	files := []gitx.ChangedFile{
		{Path: "z/.env", Status: "A"},
		{Path: "B/.env", Status: "A"},
		{Path: "a/.env", Status: "A"},
		{Path: ".github/workflows/x.yml", Status: "M"},
		{Path: "z_test.go", Status: "D"},
	}
	var order []string
	for _, flag := range CheckConfig(defaults, files, nil) {
		order = append(order, flag.Rule+" "+flag.Path)
	}
	want := []string{
		"ci-changed .github/workflows/x.yml",
		"sensitive-file B/.env",
		"sensitive-file a/.env",
		"sensitive-file z/.env",
		"test-deleted z_test.go",
	}
	if strings.Join(order, "|") != strings.Join(want, "|") {
		t.Fatalf("order = %v, want %v", order, want)
	}
}

func TestSensitiveAndCINameBoundaries(t *testing.T) {
	cases := map[string]string{
		"config/ID_RSA.pub":         RuleSensitive,
		"certs/SERVER.PEM":          RuleSensitive,
		"deploy/.env.production":    RuleSensitive,
		"app/Credentials.json":      RuleSensitive,
		"ci/Jenkinsfile":            RuleCIChanged,
		".circleci/config.yml":      RuleCIChanged,
		"sub/.gitlab-ci.yml":        RuleCIChanged,
		".github/workflows/a/b.yml": RuleCIChanged,
	}
	for filePath, rule := range cases {
		flags := CheckConfig(defaults, []gitx.ChangedFile{{Path: filePath, Status: "M"}}, nil)
		if len(flagsFor(rule, flags)) != 1 {
			t.Errorf("%s: flags = %v, want %s", filePath, flags, rule)
		}
	}
	for _, filePath := range []string{"src/environment.txt", ".envrc", "monkey.txt", ".github/CODEOWNERS", "docs/Jenkinsfile.md"} {
		if flags := CheckConfig(defaults, []gitx.ChangedFile{{Path: filePath, Status: "M"}}, nil); len(flags) != 0 {
			t.Errorf("%s: unexpected flags %v", filePath, flags)
		}
	}
}

func TestNewDependencyHandlesCRLFAndMissingNewline(t *testing.T) {
	diff := "diff --git a/requirements.txt b/requirements.txt\n--- a/requirements.txt\n+++ b/requirements.txt\n" +
		"@@ -1,1 +1,3 @@\n flask==2.0\r\n+Requests==2.31\r\n+django>=4\n\\ No newline at end of file\n"
	files := []gitx.ChangedFile{{Path: "requirements.txt", Status: "M"}}
	flags := flagsFor(RuleNewDep, CheckConfig(defaults, files, map[string]string{"requirements.txt": diff}))
	if len(flags) != 2 {
		t.Fatalf("flags = %v, want 2", flags)
	}
	if flags[0].Reason != "new requirement: Requests==2.31" {
		t.Errorf("reason = %q", flags[0].Reason)
	}
}

func TestNewDependencyVeryLongLine(t *testing.T) {
	long := "pkg" + strings.Repeat("x", 200000) + "==1.0"
	diff := "@@ -0,0 +1,1 @@\n+" + long + "\n"
	files := []gitx.ChangedFile{{Path: "sub/requirements.txt", Status: "A"}}
	flags := flagsFor(RuleNewDep, CheckConfig(defaults, files, map[string]string{"sub/requirements.txt": diff}))
	if len(flags) != 1 || !strings.HasSuffix(flags[0].Reason, long) {
		t.Fatalf("expected one flag carrying the whole line, got %d flags", len(flags))
	}
}

func TestNewDependencyPyprojectInlineArray(t *testing.T) {
	diff := "@@ -1,3 +1,3 @@\n [project]\n name = \"x\"\n-dependencies = [\"click\"]\n+dependencies = [\"click\", \"rich\"]\n"
	files := []gitx.ChangedFile{{Path: "pyproject.toml", Status: "M"}}
	flags := flagsFor(RuleNewDep, CheckConfig(defaults, files, map[string]string{"pyproject.toml": diff}))
	if len(flags) != 1 {
		t.Fatalf("flags = %v, want one for rich", flags)
	}
}
