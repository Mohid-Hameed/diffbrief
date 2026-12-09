package histfix

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const twoCommits = `-- commit: add handler --
-- file: internal/api/handler.go --
package api

func Handle() {}
-- file: old.txt --
old
-- commit: drop old --
-- delete: old.txt --
-- tag: base --
`

func gitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func buildTwoCommits(t *testing.T) string {
	t.Helper()
	history, err := Parse(strings.NewReader(twoCommits))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := Build(dir, history); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestBuildTwoCommitHistory(t *testing.T) {
	dir := buildTwoCommits(t)

	if got := gitOutput(t, dir, "rev-list", "--count", "HEAD"); got != "2" {
		t.Errorf("commit count = %s, want 2", got)
	}
	if got, want := gitOutput(t, dir, "rev-parse", "base"), gitOutput(t, dir, "rev-parse", "HEAD"); got != want {
		t.Errorf("tag base = %s, want HEAD %s", got, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "old.txt")); !os.IsNotExist(err) {
		t.Errorf("old.txt should be deleted, stat err = %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "internal/api/handler.go"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "package api\n\nfunc Handle() {}\n"; string(content) != want {
		t.Errorf("handler.go = %q, want %q", content, want)
	}
}

func TestBuildUsesFixedIdentityAndIncreasingDates(t *testing.T) {
	dir := buildTwoCommits(t)
	got := gitOutput(t, dir, "log", "--reverse", "--format=%an <%ae> %aI")
	want := "fixture <fixture@example.invalid> 2024-01-01T12:00:00Z\n" +
		"fixture <fixture@example.invalid> 2024-01-01T12:01:00Z"
	if got != want {
		t.Errorf("log =\n%s\nwant\n%s", got, want)
	}
}

func TestParseErrors(t *testing.T) {
	tests := map[string]string{
		"file before commit": "-- file: a.txt --\nx\n",
		"stray text":         "-- commit: c --\nhello\n",
		"path escapes repo":  "-- commit: c --\n-- file: ../a.txt --\nx\n",
		"absolute delete":    "-- commit: c --\n-- delete: /etc/passwd --\n",
		"empty history":      "\n",
	}
	for name, text := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(strings.NewReader(text)); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestBuildReportsDeleteOfMissingFile(t *testing.T) {
	history, err := Parse(strings.NewReader("-- commit: c --\n-- delete: nope.txt --\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Build(t.TempDir(), history); err == nil || !strings.Contains(err.Error(), "nope.txt") {
		t.Errorf("err = %v, want mention of nope.txt", err)
	}
}
