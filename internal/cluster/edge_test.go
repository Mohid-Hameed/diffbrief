package cluster

import (
	"fmt"
	"reflect"
	"testing"

	"diffbrief/internal/gitx"
)

func pairCommits(n int, a, b string) []gitx.Commit {
	commits := make([]gitx.Commit, n)
	for i := range commits {
		commits[i] = gitx.Commit{Hash: fmt.Sprint(i), Files: []string{a, b}}
	}
	return commits
}

func TestJaccardExactlyAtThresholdLinks(t *testing.T) {
	files := []gitx.ChangedFile{changed("a/x.go", 1, 0), changed("b/y.go", 1, 0)}
	history := append(pairCommits(2, "a/x.go", "b/y.go"),
		gitx.Commit{Hash: "x1", Files: []string{"a/x.go"}},
		gitx.Commit{Hash: "y1", Files: []string{"b/y.go"}})
	// 2 shared of 4 either = 0.5 exactly.
	if got := Build(files, history, 0.5); len(got) != 1 {
		t.Fatalf("score equal to threshold must link, got %v", labels(got))
	}
	if got := Build(files, history, 0.51); len(got) != 2 {
		t.Fatalf("score below threshold must not link, got %v", labels(got))
	}
}

func TestDuplicatePathInOneCommitCountsOnce(t *testing.T) {
	files := []gitx.ChangedFile{changed("a/x.go", 1, 0), changed("b/y.go", 1, 0)}
	history := []gitx.Commit{{Hash: "1", Files: []string{"a/x.go", "a/x.go", "b/y.go"}}}
	if got := Build(files, history, 0.1); len(got) != 2 {
		t.Fatalf("one commit listing a path twice is one shared commit, got %v", labels(got))
	}
}

func TestThresholdOneRequiresIdenticalHistory(t *testing.T) {
	files := []gitx.ChangedFile{changed("a/x.go", 1, 0), changed("b/y.go", 1, 0), changed("c/z.go", 1, 0)}
	history := append(pairCommits(3, "a/x.go", "b/y.go"), gitx.Commit{Hash: "z", Files: []string{"c/z.go"}})
	if got := Build(files, history, 1); len(got) != 2 {
		t.Fatalf("want x+y linked and z alone, got %v", labels(got))
	}
	history = append(history, gitx.Commit{Hash: "y", Files: []string{"b/y.go"}})
	if got := Build(files, history, 1); len(got) != 3 {
		t.Fatalf("score below 1 must not link at threshold 1, got %v", labels(got))
	}
}

func TestLinksOnlyAppearInTheirOwnCluster(t *testing.T) {
	files := []gitx.ChangedFile{changed("a/x.go", 5, 0), changed("b/y.go", 5, 0), changed("c/p.go", 1, 0), changed("d/q.go", 1, 0)}
	history := append(pairCommits(2, "a/x.go", "b/y.go"), pairCommits(2, "c/p.go", "d/q.go")...)
	got := Build(files, history, 0.5)
	if len(got) != 2 {
		t.Fatalf("want 2 clusters, got %v", labels(got))
	}
	for _, c := range got {
		if len(c.Links) != 1 {
			t.Errorf("cluster %s has links %+v, want exactly one", c.Label, c.Links)
		}
	}
	if got[0].Links[0].A != "a/x.go" {
		t.Errorf("largest cluster should hold the x/y link, got %+v", got[0].Links)
	}
}

func TestTiesBreakByLabelAndAreStable(t *testing.T) {
	files := []gitx.ChangedFile{changed("zeta/a.go", 2, 0), changed("alpha/a.go", 1, 1), changed("mid/a.go", 0, 2)}
	want := []string{"alpha", "mid", "zeta"}
	for i := 0; i < 20; i++ {
		if got := labels(Build(files, nil, 0.5)); !reflect.DeepEqual(got, want) {
			t.Fatalf("labels = %v, want %v", got, want)
		}
	}
}

func TestUnicodeAndSpacePathsClusterAndLabel(t *testing.T) {
	files := []gitx.ChangedFile{changed("src/héllo wörld/a.go", 1, 0), changed("src/héllo wörld/日本.go", 1, 0), changed("src/héllo wörld/c.go", 1, 0)}
	got := Build(files, nil, 0.5)
	if len(got) != 1 || got[0].Label != "src/héllo wörld" {
		t.Fatalf("got %v", labels(got))
	}
}

func TestZeroLineFilesStillFormClusters(t *testing.T) {
	files := []gitx.ChangedFile{{Path: "img/a.png", Status: "A", Binary: true}, {Path: "docs/b.md", Status: "M"}}
	got := Build(files, nil, 0.5)
	if len(got) != 2 || got[0].Label != "docs" {
		t.Fatalf("got %v", labels(got))
	}
}

func TestManyFilesChainThroughCoChange(t *testing.T) {
	const fileCount = 500
	files := make([]gitx.ChangedFile, fileCount)
	var history []gitx.Commit
	for i := range files {
		files[i] = changed(fmt.Sprintf("d%d/f.go", i), 1, 0)
		if i > 0 {
			history = append(history, pairCommits(2, files[i-1].Path, files[i].Path)...)
		}
	}
	got := Build(files, history, 0.3)
	if len(got) != 1 || len(got[0].Files) != fileCount || got[0].Label != "(root)" {
		t.Fatalf("want one (root) cluster of %d files, got %d clusters", fileCount, len(got))
	}
}
