package cli

import (
	"os/exec"
	"strings"
	"testing"
)

// crossDirHistory has svc/a.go and lib/b.go co-changing in 2 of the 3 commits
// that touch either, plus an unrelated other/q.go, before the base tag.
const crossDirHistory = `-- commit: c1 --
-- file: svc/a.go --
package svc // 1
-- file: lib/b.go --
package lib // 1
-- commit: c2 --
-- file: svc/a.go --
package svc // 2
-- file: lib/b.go --
package lib // 2
-- commit: c3 --
-- file: other/q.go --
package other // 1
-- commit: c4 --
-- file: lib/b.go --
package lib // 3
-- tag: base --
-- commit: agent edit --
-- file: svc/a.go --
package svc // 3
x
y
z
-- file: lib/b.go --
package lib // 4
-- file: other/q.go --
package other // 2
-- file: README.md --
# readme
`

func summaryOnly(out string) string {
	summary, _, _ := strings.Cut(out, "\nRisk flags\n")
	return summary
}

func TestCoChangeLinksAcrossDirectoriesEndToEnd(t *testing.T) {
	repo := buildRepo(t, crossDirHistory)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	want := "Cluster 1: (root) (+5 -2)\n" +
		"  M  lib/b.go  +1 -1\n" +
		"  M  svc/a.go  +4 -1\n" +
		"  linked: lib/b.go <-> svc/a.go (co-changed in 2 of 3 commits)\n"
	if !strings.Contains(out, want) {
		t.Errorf("missing block in:\n%s", out)
	}
	if got := strings.Count(summaryOnly(out), "\nCluster "); got != 3 {
		t.Errorf("want 3 clusters, got %d:\n%s", got, out)
	}
}

func TestCoChangeThresholdFlagControlsLink(t *testing.T) {
	repo := buildRepo(t, crossDirHistory)
	strict, _, _ := runCLI(t, "--repo", repo, "--base", "base", "--cochange", "0.9")
	if strings.Contains(strict, "linked:") {
		t.Errorf("2/3 must not link at 0.9:\n%s", strict)
	}
	loose, _, _ := runCLI(t, "--repo", repo, "--base", "base", "--cochange", "0.6")
	if !strings.Contains(loose, "linked: lib/b.go <-> svc/a.go (co-changed in 2 of 3 commits)") {
		t.Errorf("2/3 must link at 0.6:\n%s", loose)
	}
}

func TestHistoryLimitCountsNewestCommitsOnly(t *testing.T) {
	repo := buildRepo(t, crossDirHistory)
	for _, n := range []string{"1", "2", "3"} {
		out, _, _ := runCLI(t, "--repo", repo, "--base", "base", "--history", n)
		if strings.Contains(out, "linked:") {
			t.Errorf("--history %s should not see both c1 and c2:\n%s", n, out)
		}
	}
	out, _, _ := runCLI(t, "--repo", repo, "--base", "base", "--history", "4")
	if !strings.Contains(out, "co-changed in 2 of 3 commits") {
		t.Errorf("--history 4 should link:\n%s", out)
	}
}

func TestCommitsInsideRangeDoNotCountAsHistory(t *testing.T) {
	repo := buildRepo(t, `-- commit: seed --
-- file: svc/a.go --
a0
-- file: lib/b.go --
b0
-- tag: base --
-- commit: r1 --
-- file: svc/a.go --
a1
-- file: lib/b.go --
b1
-- commit: r2 --
-- file: svc/a.go --
a2
-- file: lib/b.go --
b2
`)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if strings.Contains(out, "linked:") {
		t.Errorf("range commits must not create links:\n%s", out)
	}
}

func TestClustersOrderedByLinesWithRootLabel(t *testing.T) {
	repo := buildRepo(t, `-- commit: seed --
-- file: keep.txt --
k
-- tag: base --
-- commit: work --
-- file: big/one.txt --
1
2
3
4
5
-- file: big/sub/two.txt --
1
-- file: small/x.txt --
1
-- file: top.txt --
1
2
`)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	var headers []string
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "Cluster ") {
			headers = append(headers, line)
		}
	}
	want := []string{
		"Cluster 1: big (+5 -0)",
		"Cluster 2: (root) (+2 -0)",
		"Cluster 3: big/sub (+1 -0)",
		"Cluster 4: small (+1 -0)",
	}
	if strings.Join(headers, "|") != strings.Join(want, "|") {
		t.Errorf("headers = %q\nwant %q\n%s", headers, want, out)
	}
}

func TestRenamedFileClustersByNewDirectory(t *testing.T) {
	repo := buildRepo(t, `-- commit: seed --
-- file: old/mover.txt --
l1
l2
l3
l4
-- file: new/stay.txt --
s
-- tag: base --
-- commit: move --
-- delete: old/mover.txt --
-- file: new/mover.txt --
l1
l2
l3
l4
l5
`)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if !strings.Contains(out, "Cluster 1: new (+1 -0)") || strings.Count(out, "Cluster ") != 1 {
		t.Errorf("rename should join new/ cluster:\n%s", out)
	}
}

func TestRiskFlagsFollowAllClusters(t *testing.T) {
	repo := buildExampleRepo(t)
	out, _, code := runCLI(t, "--repo", repo, "--base", "base", "--history", "1", "--cochange", "1")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	risks := strings.Index(out, "\nRisk flags\n")
	lastCluster := strings.LastIndex(out, "\nCluster ")
	if risks < 0 || lastCluster < 0 || risks < lastCluster {
		t.Errorf("risk section must follow all clusters:\n%s", out)
	}
	if strings.Contains(out, "linked:") {
		t.Errorf("one commit of history cannot link:\n%s", out)
	}
}

func TestDemoProgramPrintsClusters(t *testing.T) {
	cmd := exec.Command("go", "run", "./examples/demo", "-history", "examples/agent-branch.history", "--", "--base", "base")
	cmd.Dir = "../.."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("demo failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "Cluster 1:") || !strings.Contains(string(out), "linked: internal/api/handler.go <-> internal/web/routes.go") {
		t.Errorf("demo output:\n%s", out)
	}
}
