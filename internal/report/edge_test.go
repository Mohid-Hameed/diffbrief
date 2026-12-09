package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"diffbrief/internal/cluster"
	"diffbrief/internal/gitx"
	"diffbrief/internal/risk"
)

func oneFileBrief(file gitx.ChangedFile) Brief {
	clusters := []cluster.Cluster{{Label: "x", Files: []gitx.ChangedFile{file}, Added: file.Added, Deleted: file.Deleted}}
	return NewBrief("a..b", []gitx.ChangedFile{file}, clusters, nil)
}

func TestMarkdownPathWithNewlineStaysInOneTableRow(t *testing.T) {
	var out bytes.Buffer
	WriteMarkdown(&out, oneFileBrief(gitx.ChangedFile{Path: "x/a\nb.txt", Status: "A", Added: 1}))
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(line, "b.txt") {
			t.Fatalf("path newline broke the table row:\n%s", out.String())
		}
	}
}

func TestMarkdownRenamePipeInBothPathsIsEscaped(t *testing.T) {
	var out bytes.Buffer
	WriteMarkdown(&out, oneFileBrief(gitx.ChangedFile{Path: "x/n|ew.go", OldPath: "x/o|ld.go", Status: "R"}))
	if !strings.Contains(out.String(), `x/o\|ld.go -> x/n\|ew.go`) {
		t.Fatalf("pipes not escaped:\n%s", out.String())
	}
}

func TestMarkdownClusterWithNoFilesStillRenders(t *testing.T) {
	var out bytes.Buffer
	WriteMarkdown(&out, NewBrief("a..b", nil, []cluster.Cluster{{Label: "empty"}}, nil))
	if !strings.Contains(out.String(), "### empty") || !strings.HasSuffix(out.String(), "None\n") {
		t.Fatalf("unexpected output:\n%s", out.String())
	}
}

func TestMarkdownShowsCoChangeLinkAfterClusterTable(t *testing.T) {
	group := cluster.Cluster{
		Label: "api",
		Files: []gitx.ChangedFile{{Path: "api/a.go", Status: "M"}},
		Links: []cluster.Link{{A: "api/a.go", B: "web/b.go", Shared: 3, Commits: 4}},
	}
	var out bytes.Buffer
	WriteMarkdown(&out, NewBrief("a..b", nil, []cluster.Cluster{group}, nil))
	want := "| M | api/a.go | 0 | 0 |\n\nLinked: `api/a.go` <-> `web/b.go` (co-changed in 3 of 4 commits)\n"
	if !strings.Contains(out.String(), want) {
		t.Fatalf("link line missing or misplaced:\n%s", out.String())
	}
}

func TestMarkdownFlagListHasOneBulletPerFlag(t *testing.T) {
	flags := []risk.Flag{
		{Rule: "ci-changed", Path: "a b/ü.yml", Reason: "r1"},
		{Rule: "ci-changed", Path: "a b/ü.yml", Reason: "r1"},
	}
	var out bytes.Buffer
	WriteMarkdown(&out, NewBrief("a..b", nil, nil, flags))
	if got := strings.Count(out.String(), "- `ci-changed` a b/ü.yml: r1\n"); got != 2 {
		t.Fatalf("bullets = %d\n%s", got, out.String())
	}
}

func TestJSONRoundTripsHostileStrings(t *testing.T) {
	weird := "dir/\"q\"\n\t\\ é 日本 <&>.go"
	brief := oneFileBrief(gitx.ChangedFile{Path: weird, OldPath: weird + "2", Status: "R", Added: 1 << 40})
	brief.Flags = []risk.Flag{{Rule: "r", Path: weird, Reason: strings.Repeat("x", 100000)}}
	var out bytes.Buffer
	if err := WriteJSON(&out, brief); err != nil {
		t.Fatal(err)
	}
	var back struct {
		Clusters []struct {
			Files []struct {
				Path    string
				OldPath string `json:"old_path"`
				Added   int
			}
		}
		Flags []struct{ Path, Reason string }
	}
	if err := json.Unmarshal(out.Bytes(), &back); err != nil {
		t.Fatal(err)
	}
	file := back.Clusters[0].Files[0]
	if file.Path != weird || file.OldPath != weird+"2" || file.Added != 1<<40 {
		t.Fatalf("round trip mismatch: %+v", file)
	}
	if back.Flags[0].Path != weird || len(back.Flags[0].Reason) != 100000 {
		t.Fatal("flag round trip mismatch")
	}
}

func TestJSONDoesNotEscapeHTMLCharacters(t *testing.T) {
	var out bytes.Buffer
	if err := WriteJSON(&out, oneFileBrief(gitx.ChangedFile{Path: "a/<b>&c.go", Status: "M"})); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `a/<b>&c.go`) {
		t.Fatalf("paths are HTML-escaped:\n%s", out.String())
	}
}

func TestJSONEmptyBriefUsesEmptyArrays(t *testing.T) {
	var out bytes.Buffer
	if err := WriteJSON(&out, NewBrief("a..b", nil, nil, nil)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "null") {
		t.Fatalf("null in output:\n%s", out.String())
	}
}

func TestBinaryFilesCountZeroLinesInTotals(t *testing.T) {
	brief := NewBrief("a..b", []gitx.ChangedFile{{Path: "a.png", Binary: true}, {Path: "b.go", Added: 2, Deleted: 3}}, nil, nil)
	if brief.Totals != (Totals{Files: 2, Added: 2, Deleted: 3}) {
		t.Fatalf("totals = %+v", brief.Totals)
	}
}
