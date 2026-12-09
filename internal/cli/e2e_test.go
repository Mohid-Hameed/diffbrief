package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"diffbrief/internal/histfix"
)

func buildExampleRepo(t *testing.T) string {
	t.Helper()
	history, err := histfix.ParseFile(filepath.Join("..", "..", "examples", "agent-branch.history"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := histfix.Build(dir, history); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestExampleHistoryFullSummary(t *testing.T) {
	repo := buildExampleRepo(t)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) != 8 {
		t.Fatalf("want 8 lines, got %d:\n%s", len(lines), out)
	}
	if lines[0] != "Range: base..HEAD" {
		t.Errorf("line 0 = %q", lines[0])
	}
	for _, want := range []string{
		"M  .github/workflows/ci.yml",
		"M  docs/usage.md",
		"M  go.mod",
		"M  internal/api/handler.go",
		"D  internal/store/store_test.go  +0 -5",
		"M  internal/web/routes.go",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestSummaryTotalsEqualPerFileSums(t *testing.T) {
	repo := buildExampleRepo(t)
	out, _, _ := runCLI(t, "--repo", repo, "--base", "base")
	var added, deleted, files int
	for _, line := range strings.Split(out, "\n")[2:] {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		var a, d int
		counts := fields[len(fields)-2] + " " + fields[len(fields)-1]
		if _, err := fmt.Sscanf(counts, "+%d -%d", &a, &d); err != nil {
			t.Fatalf("bad line %q", line)
		}
		added += a
		deleted += d
		files++
	}
	want := fmt.Sprintf("%d files changed (+%d -%d)", files, added, deleted)
	if files != 6 || !strings.Contains(out, want) {
		t.Errorf("want %q with 6 files, got:\n%s", want, out)
	}
}

func TestRenameWithEditShowsStatusRAndBothPaths(t *testing.T) {
	repo := buildRepo(t, `-- commit: one --
-- file: old/name.txt --
l1
l2
l3
l4
l5
l6
-- tag: base --
-- commit: two --
-- delete: old/name.txt --
-- file: new/name.txt --
l1
l2
l3
l4
l5
l6
l7
`)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if !strings.Contains(out, "1 files changed (+1 -0)") {
		t.Errorf("summary wrong:\n%s", out)
	}
	if !strings.Contains(out, "R  old/name.txt -> new/name.txt  +1 -0") {
		t.Errorf("rename line missing:\n%s", out)
	}
}

func TestDemoProgramPrintsSummary(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not on PATH")
	}
	cmd := exec.Command("go", "run", "./examples/demo", "-history", "examples/agent-branch.history", "--", "--base", "base")
	cmd.Dir = filepath.Join("..", "..")
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("demo failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "6 files changed") {
		t.Errorf("output:\n%s", out)
	}
}
