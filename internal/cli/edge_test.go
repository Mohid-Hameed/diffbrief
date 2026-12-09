package cli

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func runCLI(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(args, &stdout, &stderr)
	return stdout.String(), stderr.String(), code
}

func TestEmptyRangeReportsZeroFiles(t *testing.T) {
	repo := buildRepo(t, "-- commit: one --\n-- file: a.txt --\n1\n-- tag: base --\n")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if out != "Range: base..HEAD\n0 files changed (+0 -0)\n" {
		t.Errorf("output = %q", out)
	}
}

func TestSpacesAndUnicodeInPaths(t *testing.T) {
	repo := buildRepo(t, `-- commit: one --
-- file: keep.txt --
k
-- tag: base --
-- commit: two --
-- file: my docs/read me.md --
hello
-- file: données/café.txt --
bonjour
`)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	for _, want := range []string{
		"2 files changed (+2 -0)",
		"A  my docs/read me.md  +1 -0",
		"A  données/café.txt  +1 -0",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestManyFilesAreAllCounted(t *testing.T) {
	var history strings.Builder
	history.WriteString("-- commit: one --\n-- file: seed.txt --\ns\n-- tag: base --\n-- commit: many --\n")
	const count = 300
	for i := 0; i < count; i++ {
		fmt.Fprintf(&history, "-- file: dir%d/f%d.txt --\na\nb\n", i%7, i)
	}
	repo := buildRepo(t, history.String())
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if !strings.Contains(out, "300 files changed (+600 -0)\n") {
		t.Errorf("summary wrong:\n%s", out[:min(len(out), 120)])
	}
	if got := strings.Count(out, "\n  A  "); got != count {
		t.Errorf("file lines = %d, want %d", got, count)
	}
}

func TestRenameAcrossDirectoriesKeepsFullPaths(t *testing.T) {
	repo := buildRepo(t, `-- commit: one --
-- file: src/old dir/main.go --
a
b
c
d
e
-- tag: base --
-- commit: two --
-- delete: src/old dir/main.go --
-- file: src/new dir/main.go --
a
b
c
d
e
`)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if !strings.Contains(out, "R  src/old dir/main.go -> src/new dir/main.go  +0 -0") {
		t.Errorf("rename line missing:\n%s", out)
	}
}

func TestRenameToRepoRoot(t *testing.T) {
	repo := buildRepo(t, `-- commit: one --
-- file: pkg/util.go --
a
b
c
d
e
-- tag: base --
-- commit: two --
-- delete: pkg/util.go --
-- file: util.go --
a
b
c
d
e
`)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if !strings.Contains(out, "R  pkg/util.go -> util.go  +0 -0") {
		t.Errorf("rename line missing:\n%s", out)
	}
}

func TestExplicitHeadLimitsRange(t *testing.T) {
	repo := buildRepo(t, `-- commit: one --
-- file: a.txt --
1
-- tag: base --
-- commit: two --
-- file: b.txt --
1
-- tag: mid --
-- commit: three --
-- file: c.txt --
1
`)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--head", "mid")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if !strings.HasPrefix(out, "Range: base..mid\n1 files changed (+1 -0)\n") || strings.Contains(out, "c.txt") {
		t.Errorf("output = %q", out)
	}
}

func TestNonRepositoryDirectoryFails(t *testing.T) {
	_, stderr, code := runCLI(t, "--repo", t.TempDir(), "--base", "HEAD")
	if code != 1 || !strings.Contains(stderr, "diffbrief:") {
		t.Errorf("code = %d, stderr = %q", code, stderr)
	}
}
