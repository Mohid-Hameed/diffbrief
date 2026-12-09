package cli

import (
	"fmt"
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
	summary, _, _ := strings.Cut(out, "\nRisk flags\n")
	if !strings.HasPrefix(summary, "Range: base..HEAD\n6 files changed (+20 -10)\n") {
		t.Errorf("unexpected header:\n%s", summary)
	}
	if got := strings.Count(summary, "\nCluster "); got != 5 {
		t.Errorf("want 5 clusters, got %d:\n%s", got, summary)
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
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	var added, deleted, files int
	summary, _, _ := strings.Cut(out, "\nRisk flags\n")
	for _, line := range strings.Split(summary, "\n")[2:] {
		fields := strings.Fields(line)
		if len(fields) < 3 || fields[0] == "Cluster" || fields[0] == "linked:" {
			continue
		}
		files++
		if fields[len(fields)-1] == "binary" {
			continue
		}
		var a, d int
		counts := fields[len(fields)-2] + " " + fields[len(fields)-1]
		if _, err := fmt.Sscanf(counts, "+%d -%d", &a, &d); err != nil {
			t.Fatalf("bad line %q", line)
		}
		added += a
		deleted += d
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

func TestExampleHistoryRiskFlags(t *testing.T) {
	repo := buildExampleRepo(t)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	_, section, found := strings.Cut(out, "\nRisk flags\n")
	if !found {
		t.Fatalf("no Risk flags section in:\n%s", out)
	}
	want := []string{
		"RISK ci-changed .github/workflows/ci.yml: CI configuration changed",
		"RISK new-dependency go.mod: new requirement: require github.com/hashicorp/golang-lru/v2 v2.0.7",
		"RISK test-deleted internal/store/store_test.go: test file deleted",
		"RISK test-missing internal/api/handler.go: changed without a test change in internal/api",
		"RISK test-missing internal/web/routes.go: changed without a test change in internal/web",
	}
	if got := strings.Split(strings.TrimSuffix(section, "\n"), "\n"); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("flags =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestFailOnRiskExitsOne(t *testing.T) {
	repo := buildExampleRepo(t)
	out, _, code := runCLI(t, "--repo", repo, "--base", "base", "--fail-on-risk")
	if code != 1 {
		t.Errorf("exit = %d, want 1", code)
	}
	if !strings.Contains(out, "RISK test-deleted") {
		t.Errorf("flags should still print:\n%s", out)
	}
}

func TestFailOnRiskPassesWithoutFlags(t *testing.T) {
	repo := buildRepo(t, "-- commit: one --\n-- file: a.txt --\n1\n-- tag: base --\n-- commit: two --\n-- file: a.txt --\n2\n")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--fail-on-risk")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if strings.Contains(out, "Risk flags") {
		t.Errorf("unexpected section:\n%s", out)
	}
}

func TestHandlerAndRoutesShareClusterWithLinkedLine(t *testing.T) {
	repo := buildExampleRepo(t)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	want := "Cluster 1: internal (+14 -3)\n" +
		"  M  internal/api/handler.go  +13 -2\n" +
		"  M  internal/web/routes.go  +1 -1\n" +
		"  linked: internal/api/handler.go <-> internal/web/routes.go (co-changed in 5 of 5 commits)\n"
	if !strings.Contains(out, want) {
		t.Errorf("missing cluster block in:\n%s", out)
	}
}

func TestZeroHistoryDropsCoChangeLink(t *testing.T) {
	repo := buildExampleRepo(t)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--history", "0")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if strings.Contains(out, "linked:") || strings.Contains(out, "Cluster 1: internal (") {
		t.Errorf("handler.go and routes.go should not be linked without history:\n%s", out)
	}
}

func TestInvalidClusterFlagsAreRejected(t *testing.T) {
	for _, args := range [][]string{
		{"--history", "-1"},
		{"--cochange", "0"},
		{"--cochange", "1.5"},
	} {
		_, stderr, code := runCLI(t, append([]string{"--base", "base"}, args...)...)
		if code != 2 || !strings.Contains(stderr, "diffbrief: --") {
			t.Errorf("%v: code %d, stderr %q", args, code, stderr)
		}
	}
}
