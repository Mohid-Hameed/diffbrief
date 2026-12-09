package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const formatHistory = "-- commit: one --\n-- file: a.txt --\n1\n-- tag: base --\n-- commit: two --\n-- file: src/b.go --\npackage b\n"

func TestUnknownFormatExitsTwoWithMessage(t *testing.T) {
	repo := buildRepo(t, formatHistory)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "xml")
	if code != 2 || out != "" {
		t.Fatalf("code=%d stdout=%q", code, out)
	}
	if !strings.Contains(stderr, `unknown --format "xml"`) {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestMarkdownFormat(t *testing.T) {
	repo := buildRepo(t, formatHistory)
	out, _, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "md")
	if code != 0 {
		t.Fatalf("code=%d", code)
	}
	for _, want := range []string{"# Review brief: base..HEAD", "## Clusters", "## Risk flags", "src/b.go"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestJSONFormatWritesToOutFile(t *testing.T) {
	repo := buildRepo(t, formatHistory)
	outFile := filepath.Join(t.TempDir(), "brief.json")
	out, _, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "json", "--out", outFile)
	if code != 0 || out != "" {
		t.Fatalf("code=%d stdout=%q", code, out)
	}
	content, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct{ Version int }
	if err := json.Unmarshal(content, &decoded); err != nil || decoded.Version != 1 {
		t.Errorf("version=%d err=%v content=%s", decoded.Version, err, content)
	}
}

func TestOutToMissingDirectoryFails(t *testing.T) {
	repo := buildRepo(t, formatHistory)
	outFile := filepath.Join(t.TempDir(), "missing", "brief.txt")
	_, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--out", outFile)
	if code != 1 || !strings.HasPrefix(stderr, "diffbrief:") {
		t.Errorf("code=%d stderr=%q", code, stderr)
	}
}
