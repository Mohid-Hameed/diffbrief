package gitx

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"diffbrief/internal/histfix"
)

const rangeHistory = `-- commit: initial --
-- file: keep.txt --
one
-- file: store/store.go --
package store
-- file: store/store_test.go --
package store
-- file: moved.txt --
line a
line b
line c
line d
line e
line f
-- file: edit.txt --
x
-- tag: base --
-- commit: agent work --
-- file: keep.txt --
one
two
three
-- file: fresh.txt --
new
-- file: blob.bin --
ab` + "\x00" + `cd
-- delete: store/store_test.go --
-- delete: moved.txt --
-- file: renamed/moved.txt --
line a
line b
line c
line d
line e
line f
`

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

func TestChangedFilesOnFixtureRepo(t *testing.T) {
	repo := buildRepo(t, rangeHistory)
	got, err := ChangedFiles(repo, "base", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	want := []ChangedFile{
		{Path: "blob.bin", Status: "A", Binary: true},
		{Path: "fresh.txt", Status: "A", Added: 1},
		{Path: "keep.txt", Status: "M", Added: 2},
		{OldPath: "moved.txt", Path: "renamed/moved.txt", Status: "R"},
		{Path: "store/store_test.go", Status: "D", Deleted: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

func TestRunReportsGitFailure(t *testing.T) {
	repo := buildRepo(t, rangeHistory)
	_, err := Run(repo, "rev-parse", "--verify", "no-such-ref")
	if err == nil {
		t.Fatal("expected error for unknown ref")
	}
	if !strings.Contains(err.Error(), "rev-parse --verify no-such-ref") {
		t.Errorf("error %q does not name the git command", err)
	}
}

func TestChangedFilesDiffsAgainstMergeBase(t *testing.T) {
	repo := buildRepo(t, `-- commit: initial --
-- file: shared.txt --
one
-- tag: fork --
-- commit: branch work --
-- file: feature.txt --
feature
-- tag: feature --
`)
	// Move main forward after the branch point, as a merged PR would.
	for _, args := range [][]string{
		{"checkout", "-q", "-b", "main-moved", "fork"},
		{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "noop"},
	} {
		if _, err := Run(repo, args...); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(repo, "mainonly.txt"), []byte("m\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"add", "mainonly.txt"},
		{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-q", "-m", "main change"},
	} {
		if _, err := Run(repo, args...); err != nil {
			t.Fatal(err)
		}
	}
	got, err := ChangedFiles(repo, "main-moved", "feature")
	if err != nil {
		t.Fatal(err)
	}
	want := []ChangedFile{{Path: "feature.txt", Status: "A", Added: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestChangedFilesWithTabAndQuoteInPath(t *testing.T) {
	repo := buildRepo(t, `-- commit: initial --
-- file: keep.txt --
one
-- tag: base --
-- commit: odd names --
-- file: we"ird.txt --
x
`)
	if err := os.WriteFile(filepath.Join(repo, "tab\tname.txt"), []byte("t\n"), 0o644); err != nil {
		t.Skipf("filesystem rejects tab in file name: %v", err)
	}
	for _, args := range [][]string{
		{"add", "-A"},
		{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-q", "-m", "tab"},
	} {
		if _, err := Run(repo, args...); err != nil {
			t.Fatal(err)
		}
	}
	got, err := ChangedFiles(repo, "base", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	want := []ChangedFile{
		{Path: "tab\tname.txt", Status: "A", Added: 1},
		{Path: "we\"ird.txt", Status: "A", Added: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDiffFileCarriesWholeFileContext(t *testing.T) {
	repo := buildRepo(t, `-- commit: initial --
-- file: go.mod --
module x

go 1.22

require (
	a/a v1.0.0
	b/b v1.0.0
	c/c v1.0.0
	d/d v1.0.0
	e/e v1.0.0
	f/f v1.0.0
)
-- tag: base --
-- commit: add dep --
-- file: go.mod --
module x

go 1.22

require (
	a/a v1.0.0
	b/b v1.0.0
	c/c v1.0.0
	d/d v1.0.0
	e/e v1.0.0
	f/f v1.0.0
	g/g v1.0.0
)
`)
	diff, err := DiffFile(repo, "base", "HEAD", "", "go.mod")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"+\tg/g v1.0.0", " module x", " require ("} {
		if !strings.Contains(diff, want) {
			t.Errorf("diff lacks %q:\n%s", want, diff)
		}
	}
}

func TestDiffFileRejectsOptionLikeRef(t *testing.T) {
	if _, err := DiffFile(t.TempDir(), "--output=x", "HEAD", "", "go.mod"); err == nil {
		t.Fatal("expected an error for a ref starting with '-'")
	}
}
