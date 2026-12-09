package cli

import (
	"strings"
	"testing"
)

func withConfig(configJSON string) string {
	return strings.Replace(crossDirHistory, "-- tag: base --\n",
		"-- file: .diffbrief.json --\n"+configJSON+"\n-- tag: base --\n", 1)
}

func TestConfigThresholdBreaksCoChangeLink(t *testing.T) {
	repo := buildRepo(t, withConfig(`{"cochange_threshold": 0.9}`))
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if strings.Contains(out, "linked:") {
		t.Errorf("link at jaccard 2/3 despite threshold 0.9:\n%s", out)
	}
}

func TestCochangeFlagOverridesConfigThreshold(t *testing.T) {
	repo := buildRepo(t, withConfig(`{"cochange_threshold": 0.9}`))
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--cochange", "0.5")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if !strings.Contains(out, "linked: lib/b.go <-> svc/a.go") {
		t.Errorf("flag should win over config:\n%s", out)
	}
}

func TestMarkdownReportShowsIgnoredCount(t *testing.T) {
	repo := buildRepo(t, withConfig(`{"ignore": ["README.md"]}`))
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "md")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if !strings.Contains(out, "(1 ignored)") || strings.Contains(out, "README.md") {
		t.Errorf("markdown output:\n%s", out)
	}
}

func TestIgnoredSensitiveAndManifestFilesRaiseNoFlags(t *testing.T) {
	repo := configuredRepo(t, `{"ignore": ["vendor/**", "**/*.pem", "go.mod"]}`,
		"-- file: vendor/lib/key.pem --\nK\n-- file: go.mod --\nmodule x\n\nrequire example.com/y v1.0.0\n-- file: vendor/lib/lib.go --\npackage lib\n")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--fail-on-risk")
	if code != 0 {
		t.Fatalf("exit %d: %s\n%s", code, stderr, out)
	}
	if strings.Contains(out, "RISK") || !strings.Contains(out, "(3 ignored)") {
		t.Errorf("output:\n%s", out)
	}
}

func TestCustomTestPatternsCoverSource(t *testing.T) {
	repo := configuredRepo(t, `{"test_patterns": ["**/*_spec.go"]}`,
		"-- file: app/main.go --\npackage app\n-- file: app/main_spec.go --\npackage app\n")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if strings.Contains(out, "RISK test-missing") {
		t.Errorf("source covered by custom test pattern still flagged:\n%s", out)
	}
}

func TestCustomSensitivePatternsReplaceDefaults(t *testing.T) {
	repo := configuredRepo(t, `{"sensitive": ["*.token"]}`,
		"-- file: api.token --\nabc\n-- file: .env --\nK=1\n")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if !strings.Contains(out, "RISK sensitive-file api.token") {
		t.Errorf("custom sensitive pattern missing:\n%s", out)
	}
	if strings.Contains(out, "RISK sensitive-file .env") {
		t.Errorf(".env flagged though sensitive list was replaced:\n%s", out)
	}
}

func TestRenameIntoNonIgnoredPathIsKept(t *testing.T) {
	repo := buildRepo(t, "-- commit: one --\n-- file: .diffbrief.json --\n{\"ignore\": [\"old/**\"]}\n-- file: old/a.txt --\nline1\nline2\nline3\nline4\n-- tag: base --\n-- commit: mv --\n-- delete: old/a.txt --\n-- file: new/a.txt --\nline1\nline2\nline3\nline4\n")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if strings.Contains(out, "ignored") || !strings.Contains(out, "new/a.txt") {
		t.Errorf("rename into non-ignored path was dropped:\n%s", out)
	}
}
