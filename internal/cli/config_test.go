package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diffbrief/internal/histfix"
)

func buildConfiguredRepo(t *testing.T) string {
	t.Helper()
	history, err := histfix.ParseFile(filepath.Join("..", "..", "examples", "configured.history"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := histfix.Build(dir, history); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestConfiguredHistoryIgnoresDocsAndDisablesCIRule(t *testing.T) {
	repo := buildConfiguredRepo(t)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if !strings.Contains(out, "2 files changed (+2 -2) (1 ignored)\n") {
		t.Errorf("missing totals with ignored count:\n%s", out)
	}
	if strings.Contains(out, "docs/usage.md") {
		t.Errorf("ignored file listed:\n%s", out)
	}
	if !strings.Contains(out, ".github/workflows/ci.yml") {
		t.Errorf("ci file should still be listed:\n%s", out)
	}
	if strings.Contains(out, "ci-changed") {
		t.Errorf("disabled rule fired:\n%s", out)
	}
}

func TestExplicitConfigOverridesRepoConfig(t *testing.T) {
	repo := buildConfiguredRepo(t)
	override := filepath.Join(t.TempDir(), "other.json")
	if err := os.WriteFile(override, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--config", override)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if strings.Contains(out, "ignored") || !strings.Contains(out, "RISK ci-changed") {
		t.Errorf("defaults not applied:\n%s", out)
	}
}

func TestUnknownConfigKeyFailsNamingKey(t *testing.T) {
	repo := buildConfiguredRepo(t)
	bad := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(bad, []byte(`{"ignroe": []}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--config", bad)
	if code != 1 || out != "" || !strings.Contains(stderr, "ignroe") {
		t.Errorf("code=%d out=%q stderr=%q", code, out, stderr)
	}
}

func TestMissingExplicitConfigFails(t *testing.T) {
	repo := buildConfiguredRepo(t)
	_, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--config", filepath.Join(t.TempDir(), "none.json"))
	if code != 1 || !strings.Contains(stderr, "none.json") {
		t.Errorf("code=%d stderr=%q", code, stderr)
	}
}
