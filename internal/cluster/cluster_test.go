package cluster

import (
	"reflect"
	"testing"

	"diffbrief/internal/gitx"
)

func changed(path string, added, deleted int) gitx.ChangedFile {
	return gitx.ChangedFile{Path: path, Status: "M", Added: added, Deleted: deleted}
}

func labels(clusters []Cluster) []string {
	var out []string
	for _, c := range clusters {
		out = append(out, c.Label)
	}
	return out
}

func TestCoChangingFilesInDifferentDirsShareCluster(t *testing.T) {
	files := []gitx.ChangedFile{changed("internal/api/handler.go", 3, 1), changed("internal/web/routes.go", 2, 0)}
	history := []gitx.Commit{
		{Hash: "a", Files: []string{"internal/api/handler.go", "internal/web/routes.go"}},
		{Hash: "b", Files: []string{"internal/api/handler.go", "internal/web/routes.go"}},
		{Hash: "c", Files: []string{"internal/api/handler.go"}},
	}
	clusters := Build(files, history, 0.5)
	if len(clusters) != 1 {
		t.Fatalf("want 1 cluster, got %v", labels(clusters))
	}
	c := clusters[0]
	if c.Label != "internal" || c.Added != 5 || c.Deleted != 1 {
		t.Errorf("unexpected cluster %+v", c)
	}
	want := []Link{{A: "internal/api/handler.go", B: "internal/web/routes.go", Shared: 2, Commits: 3}}
	if !reflect.DeepEqual(c.Links, want) {
		t.Errorf("links = %+v, want %+v", c.Links, want)
	}
}

func TestSingleSharedCommitDoesNotLink(t *testing.T) {
	files := []gitx.ChangedFile{changed("api/a.go", 1, 0), changed("web/b.go", 1, 0)}
	history := []gitx.Commit{{Hash: "a", Files: []string{"api/a.go", "web/b.go"}}}
	if clusters := Build(files, history, 0.5); len(clusters) != 2 {
		t.Fatalf("want 2 clusters, got %v", labels(clusters))
	}
}

func TestLowJaccardDoesNotLink(t *testing.T) {
	files := []gitx.ChangedFile{changed("api/a.go", 1, 0), changed("web/b.go", 1, 0)}
	history := []gitx.Commit{
		{Files: []string{"api/a.go", "web/b.go"}},
		{Files: []string{"api/a.go", "web/b.go"}},
		{Files: []string{"api/a.go"}},
		{Files: []string{"api/a.go"}},
		{Files: []string{"web/b.go"}},
		{Files: []string{"web/b.go"}},
	}
	if clusters := Build(files, history, 0.5); len(clusters) != 2 {
		t.Fatalf("want 2 clusters, got %v", labels(clusters))
	}
	if clusters := Build(files, history, 0.25); len(clusters) != 1 {
		t.Fatalf("threshold 0.25 should link, got %v", labels(clusters))
	}
}

func TestSameDirectoryLinksWithoutHistory(t *testing.T) {
	files := []gitx.ChangedFile{changed("pkg/b.go", 1, 0), changed("pkg/a.go", 1, 0), changed("other/c.go", 1, 0)}
	clusters := Build(files, nil, 0.5)
	if len(clusters) != 2 {
		t.Fatalf("want 2 clusters, got %v", labels(clusters))
	}
	if clusters[0].Label != "pkg" || clusters[1].Label != "other" {
		t.Fatalf("unexpected labels %v", labels(clusters))
	}
	if got := clusters[0].Files; got[0].Path != "pkg/a.go" || got[1].Path != "pkg/b.go" {
		t.Errorf("files not sorted: %+v", got)
	}
}

func TestOrderingAndRootLabel(t *testing.T) {
	files := []gitx.ChangedFile{
		changed("README.md", 1, 0),
		changed("big/x.go", 50, 10),
		changed("aaa/y.go", 1, 0),
	}
	clusters := Build(files, nil, 0.5)
	if got, want := labels(clusters), []string{"big", "(root)", "aaa"}; !reflect.DeepEqual(got, want) {
		t.Errorf("labels = %v, want %v", got, want)
	}
}

func TestLabelUsesWholeDirectoryComponents(t *testing.T) {
	files := []gitx.ChangedFile{changed("api/a.go", 1, 0), changed("apix/b.go", 1, 0)}
	history := []gitx.Commit{
		{Files: []string{"api/a.go", "apix/b.go"}},
		{Files: []string{"api/a.go", "apix/b.go"}},
	}
	clusters := Build(files, history, 0.5)
	if len(clusters) != 1 || clusters[0].Label != "(root)" {
		t.Errorf("labels = %v", labels(clusters))
	}
}

func TestBuildEmpty(t *testing.T) {
	if clusters := Build(nil, nil, 0.5); clusters != nil {
		t.Errorf("got %v", clusters)
	}
}
