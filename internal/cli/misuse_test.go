package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const misuseHistory = "-- commit: one --\n-- file: a.txt --\n1\n-- tag: base --\n-- commit: two --\n-- file: b.txt --\n2\n"

func TestUnexpectedPositionalArgumentIsRejected(t *testing.T) {
	repo := buildRepo(t, misuseHistory)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "stray")
	if code == 0 {
		t.Fatalf("exit 0 with stray argument; stdout:\n%s", out)
	}
	if !strings.Contains(stderr, "stray") {
		t.Errorf("stderr should name the stray argument: %q", stderr)
	}
}

func TestUnknownFlagFailsWithUsage(t *testing.T) {
	out, stderr, code := runCLI(t, "--bogus")
	if code != 2 || out != "" {
		t.Errorf("code=%d stdout=%q", code, out)
	}
	if !strings.Contains(stderr, "bogus") {
		t.Errorf("stderr should mention the flag: %q", stderr)
	}
}

func TestExplicitEmptyBaseIsRejected(t *testing.T) {
	repo := buildRepo(t, misuseHistory)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "")
	if code == 0 || out != "" {
		t.Fatalf("code=%d stdout=%q", code, out)
	}
	if !strings.Contains(stderr, "--base") {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestMissingRepoDirectoryFails(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope")
	out, stderr, code := runCLI(t, "--repo", missing, "--base", "HEAD")
	if code == 0 || out != "" {
		t.Fatalf("code=%d stdout=%q", code, out)
	}
	if !strings.HasPrefix(stderr, "diffbrief:") {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestRepoPathIsAFileFails(t *testing.T) {
	file := filepath.Join(t.TempDir(), "plain.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, stderr, code := runCLI(t, "--repo", file, "--base", "HEAD")
	if code == 0 || out != "" || stderr == "" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, stderr)
	}
}

func TestUnknownHeadRefFails(t *testing.T) {
	repo := buildRepo(t, misuseHistory)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--head", "no-such-ref")
	if code == 0 || out != "" {
		t.Fatalf("code=%d stdout=%q", code, out)
	}
	if !strings.Contains(stderr, "no-such-ref") {
		t.Errorf("stderr should name the ref: %q", stderr)
	}
}

func TestOptionLikeBaseIsNotPassedToGit(t *testing.T) {
	repo := buildRepo(t, misuseHistory)
	victim := filepath.Join(t.TempDir(), "written-by-git")
	_, _, code := runCLI(t, "--repo", repo, "--base=--output="+victim, "--head", "HEAD")
	if code == 0 {
		t.Errorf("option-like base should be rejected")
	}
	if _, err := os.Stat(victim + "..HEAD"); err == nil {
		t.Errorf("git treated the base as an option and wrote a file")
	}
}

func TestRangeSyntaxInBaseFails(t *testing.T) {
	repo := buildRepo(t, misuseHistory)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base..HEAD")
	if code == 0 {
		t.Fatalf("exit 0 for base containing ..; stdout:\n%s", out)
	}
	if stderr == "" {
		t.Errorf("expected an error message")
	}
}
