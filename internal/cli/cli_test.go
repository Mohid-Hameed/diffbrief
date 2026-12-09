package cli

import (
	"bytes"
	"strings"
	"testing"

	"diffbrief/internal/histfix"
)

func TestRunVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"--version"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if !strings.Contains(stdout.String(), "diffbrief 0.1.0-dev") {
		t.Errorf("stdout = %q, want it to contain %q", stdout.String(), "diffbrief 0.1.0-dev")
	}
}

func TestRunWithoutArgsPrintsUsage(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(nil, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "usage: diffbrief") {
		t.Errorf("stderr = %q, want usage text", stderr.String())
	}
}

func buildRepo(t *testing.T, content string) string {
	t.Helper()
	history, err := histfix.Parse(strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := histfix.Build(dir, history); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRunPrintsRangeSummary(t *testing.T) {
	repo := buildRepo(t, `-- commit: one --
-- file: a.txt --
1
2
-- file: old.txt --
x
y
z
-- file: keep.txt --
k
-- tag: base --
-- commit: two --
-- file: a.txt --
1
2
3
-- file: new.txt --
p
q
r
s
-- delete: old.txt --
-- delete: keep.txt --
`)
	var stdout, stderr bytes.Buffer
	code := Run([]string{"--repo", repo, "--base", "base"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{
		"Range: base..HEAD\n",
		"4 files changed (+5 -4)\n",
		"M  a.txt  +1 -0",
		"D  keep.txt  +0 -1",
		"D  old.txt  +0 -3",
		"A  new.txt  +4 -0",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestRunShowsRenameWithBothPaths(t *testing.T) {
	repo := buildRepo(t, `-- commit: one --
-- file: old/name.txt --
a
b
c
d
-- tag: base --
-- commit: two --
-- delete: old/name.txt --
-- file: new/name.txt --
a
b
c
d
`)
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"--repo", repo, "--base", "base"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "R  old/name.txt -> new/name.txt  +0 -0") {
		t.Errorf("rename line missing:\n%s", stdout.String())
	}
	if !strings.Contains(stdout.String(), "1 files changed (+0 -0)") {
		t.Errorf("summary missing:\n%s", stdout.String())
	}
}

func TestRunRequiresBase(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"--repo", "."}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "--base is required") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestRunReportsUnknownRef(t *testing.T) {
	repo := buildRepo(t, "-- commit: one --\n-- file: a.txt --\n1\n")
	var stdout, stderr bytes.Buffer
	code := Run([]string{"--repo", repo, "--base", "nope"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "nope") {
		t.Errorf("stderr = %q, want it to name the bad ref", stderr.String())
	}
}
