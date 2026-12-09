package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func configuredRepo(t *testing.T, configJSON, changes string) string {
	t.Helper()
	return buildRepo(t, "-- commit: one --\n-- file: .diffbrief.json --\n"+configJSON+"\n-- file: keep.txt --\nk\n-- tag: base --\n-- commit: two --\n"+changes)
}

func TestEveryChangedFileIgnoredStillReportsCount(t *testing.T) {
	repo := configuredRepo(t, `{"ignore": ["docs/**", "*.md"]}`,
		"-- file: docs/a.txt --\n1\n-- file: top.md --\n1\n-- file: x/y.md --\n1\n")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if out != "Range: base..HEAD\n0 files changed (+0 -0) (3 ignored)\n" {
		t.Errorf("output = %q", out)
	}
}

func TestIgnorePatternsMatchSpacesAndUnicode(t *testing.T) {
	repo := configuredRepo(t, `{"ignore": ["my docs/**", "données/caf?.txt"]}`,
		"-- file: my docs/read me.md --\nhi\n-- file: données/café.txt --\nbonjour\n-- file: données/thé.txt --\nx\n")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if !strings.Contains(out, "1 files changed (+1 -0) (2 ignored)") || !strings.Contains(out, "données/thé.txt") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

func TestJSONReportCarriesIgnoredCount(t *testing.T) {
	repo := configuredRepo(t, `{"ignore": ["docs/**"]}`, "-- file: docs/a.txt --\n1\n-- file: b.txt --\n1\n")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "json")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	var doc struct {
		Totals struct{ Files, Ignored int }
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Totals.Files != 1 || doc.Totals.Ignored != 1 {
		t.Errorf("totals = %+v", doc.Totals)
	}
}

func TestSourceExtensionsOverrideLimitsTestMissing(t *testing.T) {
	repo := configuredRepo(t, `{"source_extensions": [".zig"]}`,
		"-- file: a/main.go --\npackage a\n-- file: a/main.zig --\nfn\n")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if !strings.Contains(out, "test-missing") || !strings.Contains(out, "a/main.zig") {
		t.Errorf("zig source should be flagged:\n%s", out)
	}
	if strings.Contains(out, "RISK test-missing a/main.go") {
		t.Errorf("go file flagged although .go is not a source extension:\n%s", out)
	}
}

func TestDisablingEveryRuleSilencesFailOnRisk(t *testing.T) {
	repo := configuredRepo(t,
		`{"disable_rules": ["test-missing","test-deleted","new-dependency","ci-changed","sensitive-file"]}`,
		"-- file: a/main.go --\npackage a\n-- file: .env --\nK=1\n-- file: .github/workflows/ci.yml --\non: push\n")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--fail-on-risk")
	if code != 0 || strings.Contains(out, "RISK") {
		t.Errorf("code=%d stderr=%q out:\n%s", code, stderr, out)
	}
}
