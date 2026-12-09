package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type briefDoc struct {
	Version  int `json:"version"`
	Range    string
	Totals   struct{ Files, Added, Deleted int }
	Clusters []struct {
		Label   string
		Added   int
		Deleted int
		Files   []struct {
			Status, Path string
			OldPath      string `json:"old_path"`
			Added        int
			Deleted      int
			Binary       bool
		}
		Links []struct {
			A, B            string
			Shared, Commits int
		}
	}
	Flags []struct{ Rule, Path, Reason string }
}

func decodeBrief(t *testing.T, out string) briefDoc {
	t.Helper()
	var doc briefDoc
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	return doc
}

func TestExampleBranchFormatsAgreeOnFlags(t *testing.T) {
	repo := buildExampleRepo(t)
	text, _, _ := runCLI(t, "--repo", repo, "--base", "base")
	md, _, _ := runCLI(t, "--repo", repo, "--base", "base", "--format", "md")
	js, _, _ := runCLI(t, "--repo", repo, "--base", "base", "--format", "json")
	doc := decodeBrief(t, js)

	var textFlags, mdFlags, jsonFlags []string
	for _, line := range strings.Split(text, "\n") {
		if rest, ok := strings.CutPrefix(line, "RISK "); ok {
			textFlags = append(textFlags, rest)
		}
	}
	for _, line := range strings.Split(md, "\n") {
		if rest, ok := strings.CutPrefix(line, "- `"); ok {
			rule, tail, _ := strings.Cut(rest, "` ")
			mdFlags = append(mdFlags, rule+" "+tail)
		}
	}
	for _, f := range doc.Flags {
		jsonFlags = append(jsonFlags, f.Rule+" "+f.Path+": "+f.Reason)
	}
	if len(textFlags) != 5 {
		t.Fatalf("expected 5 flags in text, got %d:\n%s", len(textFlags), text)
	}
	if strings.Join(textFlags, "\n") != strings.Join(mdFlags, "\n") {
		t.Errorf("md flags differ from text:\n%v\n%v", mdFlags, textFlags)
	}
	if strings.Join(textFlags, "\n") != strings.Join(jsonFlags, "\n") {
		t.Errorf("json flags differ from text:\n%v\n%v", jsonFlags, textFlags)
	}
}

func TestExampleBranchJSONTotalsMatchFilesAndClusters(t *testing.T) {
	repo := buildExampleRepo(t)
	js, _, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "json")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	doc := decodeBrief(t, js)
	if doc.Version != 1 || doc.Range != "base..HEAD" {
		t.Errorf("version=%d range=%q", doc.Version, doc.Range)
	}
	files, added, deleted := 0, 0, 0
	for _, c := range doc.Clusters {
		clusterAdded, clusterDeleted := 0, 0
		for _, f := range c.Files {
			files++
			clusterAdded += f.Added
			clusterDeleted += f.Deleted
		}
		if clusterAdded != c.Added || clusterDeleted != c.Deleted {
			t.Errorf("cluster %q totals +%d -%d, files sum +%d -%d", c.Label, c.Added, c.Deleted, clusterAdded, clusterDeleted)
		}
		added += clusterAdded
		deleted += clusterDeleted
	}
	if doc.Totals.Files != files || doc.Totals.Added != added || doc.Totals.Deleted != deleted {
		t.Errorf("totals %+v, sums %d +%d -%d", doc.Totals, files, added, deleted)
	}
	if len(doc.Clusters) == 0 || len(doc.Clusters[0].Links) != 1 {
		t.Fatalf("expected handler/routes link in first cluster: %+v", doc.Clusters)
	}
	if l := doc.Clusters[0].Links[0]; l.Shared != 5 || l.Commits != 5 {
		t.Errorf("link = %+v", l)
	}
}

func TestJSONKeyOrderIsFixed(t *testing.T) {
	repo := buildExampleRepo(t)
	js, _, _ := runCLI(t, "--repo", repo, "--base", "base", "--format", "json")
	last := -1
	for _, key := range []string{`"version"`, `"range"`, `"totals"`, `"clusters"`, `"flags"`} {
		idx := strings.Index(js, "\n  "+key)
		if idx <= last {
			t.Fatalf("key %s out of order or missing (idx %d, prev %d)", key, idx, last)
		}
		last = idx
	}
	if !strings.HasSuffix(js, "}\n") {
		t.Errorf("JSON should end with a newline")
	}
}

func TestOutFileMatchesStdoutForEveryFormat(t *testing.T) {
	repo := buildExampleRepo(t)
	for _, format := range []string{"text", "md", "json"} {
		stdout, _, _ := runCLI(t, "--repo", repo, "--base", "base", "--format", format)
		target := filepath.Join(t.TempDir(), "brief.out")
		out, _, code := runCLI(t, "--repo", repo, "--base", "base", "--format", format, "--out", target)
		if code != 0 || out != "" {
			t.Fatalf("%s: code=%d stdout=%q", format, code, out)
		}
		written, err := os.ReadFile(target)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(written, []byte(stdout)) || stdout == "" {
			t.Errorf("%s: file differs from stdout", format)
		}
	}
}

func TestMarkdownStructureOnExampleBranch(t *testing.T) {
	repo := buildExampleRepo(t)
	md, _, _ := runCLI(t, "--repo", repo, "--base", "base", "--format", "md")
	if !strings.HasPrefix(md, "# Review brief: base..HEAD\n\n6 files changed (+20 -10)\n") {
		t.Errorf("header wrong:\n%s", md)
	}
	if got := strings.Count(md, "\n### "); got != 5 {
		t.Errorf("want 5 cluster headings, got %d", got)
	}
	if got := strings.Count(md, "| Status | File | + | - |"); got != 5 {
		t.Errorf("want 5 table headers, got %d", got)
	}
	if !strings.Contains(md, "- `test-deleted` internal/store/store_test.go") {
		t.Errorf("flag bullet with backticked rule missing:\n%s", md)
	}
	if strings.Contains(md, "\nNone\n") {
		t.Errorf("None must only appear without flags")
	}
}

func TestCleanBranchMarkdownAndJSONShowNoFlags(t *testing.T) {
	repo := buildRepo(t, "-- commit: one --\n-- file: a.txt --\n1\n-- tag: base --\n-- commit: two --\n-- file: notes.txt --\nhello\n")
	md, _, _ := runCLI(t, "--repo", repo, "--base", "base", "--format", "md")
	if !strings.HasSuffix(md, "## Risk flags\n\nNone\n") {
		t.Errorf("md tail:\n%s", md)
	}
	js, _, _ := runCLI(t, "--repo", repo, "--base", "base", "--format", "json")
	if !strings.Contains(js, `"flags": []`) {
		t.Errorf("json flags should be []:\n%s", js)
	}
}

func TestRenameAndPipePathsRenderInMarkdownAndJSON(t *testing.T) {
	body := strings.Repeat("a line of content\n", 20)
	history := "-- commit: one --\n-- file: old/name.txt --\n" + body + "-- tag: base --\n" +
		"-- commit: two --\n-- delete: old/name.txt --\n-- file: new_name.txt --\n" + body +
		"-- file: a|b.txt --\npipe\n"
	repo := buildRepo(t, history)
	md, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "md")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if !strings.Contains(md, `| a\|b.txt |`) {
		t.Errorf("pipe path not escaped:\n%s", md)
	}
	if !strings.Contains(md, "old/name.txt -> new_name.txt") {
		t.Errorf("rename not shown:\n%s", md)
	}
	js, _, _ := runCLI(t, "--repo", repo, "--base", "base", "--format", "json")
	found := map[string]bool{}
	for _, c := range decodeBrief(t, js).Clusters {
		for _, f := range c.Files {
			if f.Path == "a|b.txt" {
				found["pipe"] = true
			}
			if f.Path == "new_name.txt" && f.OldPath == "old/name.txt" && strings.HasPrefix(f.Status, "R") {
				found["rename"] = true
			}
		}
	}
	if len(found) != 2 {
		t.Errorf("json missing entries, found %v:\n%s", found, js)
	}
}

func TestFailOnRiskKeepsJSONOnStdout(t *testing.T) {
	repo := buildExampleRepo(t)
	js, _, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "json", "--fail-on-risk")
	if code != 1 {
		t.Fatalf("exit %d", code)
	}
	if doc := decodeBrief(t, js); len(doc.Flags) != 5 {
		t.Errorf("flags = %d", len(doc.Flags))
	}
}
