package report

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"diffbrief/internal/cluster"
	"diffbrief/internal/gitx"
	"diffbrief/internal/risk"
)

var update = flag.Bool("update", false, "rewrite golden files")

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

func hookBrief() Brief {
	brief := sampleBrief()
	brief.HookOutput = "hook: 3 files in 2 clusters\n"
	return brief
}

func TestNewBriefSumsTotals(t *testing.T) {
	got := sampleBrief().Totals
	want := Totals{Files: 3, Added: 35, Deleted: 5}
	if got != want {
		t.Fatalf("totals = %+v, want %+v", got, want)
	}
}

func checkGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Fatalf("output differs from %s\ngot:\n%s\nwant:\n%s", name, got, want)
	}
}

func TestWriteTextMatchesGolden(t *testing.T) {
	tests := map[string]Brief{
		"text.golden":          sampleBrief(),
		"text_no_flags.golden": NewBrief("a..b", nil, nil, nil),
		"text_hook.golden":     hookBrief(),
	}
	for name, brief := range tests {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			WriteText(&out, brief)
			checkGolden(t, name, out.String())
		})
	}
}

func TestWriteMarkdownMatchesGolden(t *testing.T) {
	pipeName := NewBrief("a..b", nil, []cluster.Cluster{{
		Label: "x", Files: []gitx.ChangedFile{{Path: "x/a|b.go", Status: "A", Added: 1}},
	}}, nil)
	tests := map[string]Brief{
		"markdown.golden":          sampleBrief(),
		"markdown_no_flags.golden": NewBrief("a..b", nil, nil, nil),
		"markdown_pipe.golden":     pipeName,
		"markdown_hook.golden":     hookBrief(),
	}
	for name, brief := range tests {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			WriteMarkdown(&out, brief)
			checkGolden(t, name, out.String())
		})
	}
}

func TestWriteJSONMatchesGolden(t *testing.T) {
	tests := map[string]Brief{
		"json.golden":          sampleBrief(),
		"json_no_flags.golden": NewBrief("a..b", nil, nil, nil),
		"json_hook.golden":     hookBrief(),
	}
	for name, brief := range tests {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if err := WriteJSON(&out, brief); err != nil {
				t.Fatal(err)
			}
			checkGolden(t, name, out.String())
		})
	}
}

func TestWriteJSONIsValidAndVersioned(t *testing.T) {
	var out bytes.Buffer
	if err := WriteJSON(&out, sampleBrief()); err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Version  int `json:"version"`
		Clusters []struct {
			Files []struct {
				OldPath string `json:"old_path"`
			} `json:"files"`
		} `json:"clusters"`
	}
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Version != 1 {
		t.Fatalf("version = %d, want 1", decoded.Version)
	}
	if got := decoded.Clusters[0].Files[1].OldPath; got != "api/router.go" {
		t.Fatalf("old_path = %q", got)
	}
}
