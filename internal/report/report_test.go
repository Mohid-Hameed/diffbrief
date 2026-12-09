package report

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"diffbrief/internal/cluster"
	"diffbrief/internal/gitx"
	"diffbrief/internal/risk"
)

func sampleBrief() Brief {
	api := []gitx.ChangedFile{
		{Path: "api/handler.go", Status: "M", Added: 30, Deleted: 4},
		{Path: "api/routes.go", OldPath: "api/router.go", Status: "R", Added: 5, Deleted: 1},
	}
	assets := []gitx.ChangedFile{
		{Path: "assets/logo.png", Status: "A", Binary: true},
	}
	clusters := []cluster.Cluster{
		{
			Label: "api", Files: api, Added: 35, Deleted: 5,
			Links: []cluster.Link{{A: "api/handler.go", B: "api/routes.go", Shared: 3, Commits: 4}},
		},
		{Label: "assets", Files: assets},
	}
	flags := []risk.Flag{
		{Rule: "test-missing", Path: "api/handler.go", Reason: "source changed without a test"},
		{Rule: "sensitive-file", Path: ".env", Reason: "looks like a secrets file"},
	}
	all := append(append([]gitx.ChangedFile{}, api...), assets...)
	return NewBrief("base..HEAD", all, clusters, flags)
}

func TestNewBriefSumsTotals(t *testing.T) {
	got := sampleBrief().Totals
	want := Totals{Files: 3, Added: 35, Deleted: 5}
	if got != want {
		t.Fatalf("totals = %+v, want %+v", got, want)
	}
}

func TestWriteTextMatchesGolden(t *testing.T) {
	tests := map[string]Brief{
		"text.golden":          sampleBrief(),
		"text_no_flags.golden": NewBrief("a..b", nil, nil, nil),
	}
	for name, brief := range tests {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			WriteText(&out, brief)
			want, err := os.ReadFile(filepath.Join("testdata", name))
			if err != nil {
				t.Fatal(err)
			}
			if out.String() != string(want) {
				t.Fatalf("output differs from %s\ngot:\n%s\nwant:\n%s", name, out.String(), want)
			}
		})
	}
}
