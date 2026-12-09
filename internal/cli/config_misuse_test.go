package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInvalidRepoConfigFailsWithoutOutput(t *testing.T) {
	cases := []struct {
		name   string
		config string
		want   string
	}{
		{"truncated json", `{"ignore": ["docs/**"`, ""},
		{"empty file", ``, ""},
		{"not an object", `["ignore"]`, ""},
		{"null document", `null`, ""},
		{"trailing data", `{} {}`, ""},
		{"list given as string", `{"ignore": "docs/**"}`, "ignore"},
		{"threshold as string", `{"cochange_threshold": "high"}`, "cochange_threshold"},
		{"threshold zero", `{"cochange_threshold": 0}`, "cochange_threshold"},
		{"threshold above one", `{"cochange_threshold": 1.5}`, "cochange_threshold"},
		{"threshold negative", `{"cochange_threshold": -0.2}`, "cochange_threshold"},
		{"unclosed bracket pattern", `{"ignore": ["[abc"]}`, "ignore"},
		{"empty pattern", `{"sensitive": [""]}`, "sensitive"},
		{"unknown nested-looking key", `{"ignore": [], "Ignore2": 1}`, "Ignore2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := configuredRepo(t, tc.config, "-- file: a.txt --\n1\n")
			out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
			if code == 0 || out != "" {
				t.Fatalf("code=%d out=%q stderr=%q", code, out, stderr)
			}
			if strings.TrimSpace(stderr) == "" || strings.Contains(stderr, "goroutine") || strings.Contains(stderr, "panic") {
				t.Errorf("stderr not a clear message: %q", stderr)
			}
			if !strings.Contains(stderr, tc.want) {
				t.Errorf("stderr %q should mention %q", stderr, tc.want)
			}
		})
	}
}

func TestConfigPathIsADirectoryFails(t *testing.T) {
	repo := configuredRepo(t, `{}`, "-- file: a.txt --\n1\n")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--config", t.TempDir())
	if code == 0 || out != "" || strings.TrimSpace(stderr) == "" {
		t.Errorf("code=%d out=%q stderr=%q", code, out, stderr)
	}
}

func TestConfigErrorDoesNotCreateOutFile(t *testing.T) {
	repo := configuredRepo(t, `{"bogus": 1}`, "-- file: a.txt --\n1\n")
	outFile := filepath.Join(t.TempDir(), "brief.json")
	_, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "json", "--out", outFile)
	if code == 0 || !strings.Contains(stderr, "bogus") {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	if _, err := os.Stat(outFile); err == nil {
		t.Error("out file created despite config error")
	}
}

func TestConfigFlagWithoutValueIsRejected(t *testing.T) {
	repo := configuredRepo(t, `{}`, "-- file: a.txt --\n1\n")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--config")
	if code == 0 || out != "" || strings.TrimSpace(stderr) == "" {
		t.Errorf("code=%d out=%q stderr=%q", code, out, stderr)
	}
}

func TestExplicitConfigIgnoresBrokenRepoConfig(t *testing.T) {
	repo := configuredRepo(t, `{broken`, "-- file: a.txt --\n1\n")
	good := filepath.Join(t.TempDir(), "good.json")
	if err := os.WriteFile(good, []byte(`{"ignore": ["a.txt"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--config", good)
	if code != 0 || !strings.Contains(out, "(1 ignored)") {
		t.Errorf("code=%d out=%q stderr=%q", code, out, stderr)
	}
}
