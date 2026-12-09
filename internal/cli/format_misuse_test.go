package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormatValuesAreCaseSensitiveAndNonEmpty(t *testing.T) {
	repo := buildRepo(t, formatHistory)
	for _, format := range []string{"", "MD", "JSON", "markdown", " md"} {
		out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--format", format)
		if code != 2 || out != "" || !strings.Contains(stderr, "unknown --format") {
			t.Errorf("format %q: code=%d stdout=%q stderr=%q", format, code, out, stderr)
		}
	}
}

func TestUnknownFormatDoesNotCreateOutFile(t *testing.T) {
	repo := buildRepo(t, formatHistory)
	outFile := filepath.Join(t.TempDir(), "brief.out")
	_, _, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "xml", "--out", outFile)
	if code != 2 {
		t.Fatalf("code=%d", code)
	}
	if _, err := os.Stat(outFile); err == nil {
		t.Error("out file was created despite the usage error")
	}
}

func TestGitFailureDoesNotCreateOutFile(t *testing.T) {
	repo := buildRepo(t, formatHistory)
	outFile := filepath.Join(t.TempDir(), "brief.md")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "no-such-ref", "--format", "md", "--out", outFile)
	if code != 1 || out != "" || !strings.HasPrefix(stderr, "diffbrief:") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, stderr)
	}
	if _, err := os.Stat(outFile); err == nil {
		t.Error("out file was created although git failed")
	}
}

func TestOutPathThatIsADirectoryFails(t *testing.T) {
	repo := buildRepo(t, formatHistory)
	for _, format := range []string{"text", "md", "json"} {
		out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--format", format, "--out", t.TempDir())
		if code != 1 || out != "" || !strings.HasPrefix(stderr, "diffbrief:") {
			t.Errorf("%s: code=%d stdout=%q stderr=%q", format, code, out, stderr)
		}
	}
}

func TestOutFileReplacesExistingContent(t *testing.T) {
	repo := buildRepo(t, formatHistory)
	outFile := filepath.Join(t.TempDir(), "brief.md")
	stale := strings.Repeat("stale line\n", 500)
	if err := os.WriteFile(outFile, []byte(stale), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "md", "--out", outFile)
	if code != 0 {
		t.Fatalf("code=%d", code)
	}
	content, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(content), "stale") || !strings.HasPrefix(string(content), "# Review brief: base..HEAD") {
		t.Errorf("out file not replaced:\n%.200s", content)
	}
}

func TestFailOnRiskStillWritesOutFile(t *testing.T) {
	const history = "-- commit: one --\n-- file: a.txt --\n1\n-- tag: base --\n-- commit: two --\n-- file: .env --\nKEY=1\n"
	repo := buildRepo(t, history)
	outFile := filepath.Join(t.TempDir(), "brief.json")
	out, _, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "json", "--out", outFile, "--fail-on-risk")
	if code != 1 || out != "" {
		t.Fatalf("code=%d stdout=%q", code, out)
	}
	content, err := os.ReadFile(outFile)
	if err != nil || !strings.Contains(string(content), "sensitive-file") {
		t.Errorf("err=%v content=%s", err, content)
	}
}

func TestFormatFlagWithoutValueIsRejected(t *testing.T) {
	repo := buildRepo(t, formatHistory)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--format")
	if code != 2 || out != "" || stderr == "" {
		t.Errorf("code=%d stdout=%q stderr=%q", code, out, stderr)
	}
}

func TestOutFlagWithoutValueIsRejected(t *testing.T) {
	repo := buildRepo(t, formatHistory)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--out")
	if code != 2 || out != "" || stderr == "" {
		t.Errorf("code=%d stdout=%q stderr=%q", code, out, stderr)
	}
}
