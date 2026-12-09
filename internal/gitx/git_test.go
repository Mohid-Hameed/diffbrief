package gitx

import (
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
