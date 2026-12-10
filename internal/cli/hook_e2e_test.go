package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCountfilesHookReportsFilesAndClustersOfTheBrief(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "countfiles")
	build := exec.Command("go", "build", "-o", bin, "../../examples/hooks/countfiles")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	repo := buildExampleRepo(t)
	jsonOut, _, _ := runCLI(t, "--repo", repo, "--base", "base", "--format", "json")
	var doc struct {
		Clusters []json.RawMessage
	}
	if err := json.Unmarshal([]byte(jsonOut), &doc); err != nil {
		t.Fatal(err)
	}
	want := "hook: 6 files in " + strconv.Itoa(len(doc.Clusters)) + " clusters"
	for _, format := range []string{"text", "md"} {
		out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--format", format, "--hook", bin)
		if code != 0 || stderr != "" {
			t.Fatalf("%s: exit %d stderr %q", format, code, stderr)
		}
		if !strings.Contains(out, want) {
			t.Errorf("%s: output lacks %q:\n%s", format, want, out)
		}
	}
}

func TestHookSeesConfigFilteredBrief(t *testing.T) {
	repo := configuredRepo(t, `{"ignore": ["docs/**"]}`,
		"-- file: docs/a.txt --\n1\n-- file: docs/b.txt --\n1\n-- file: b.txt --\n1\n")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--hook", hookArg(t, "summarize"))
	if code != 0 || stderr != "" {
		t.Fatalf("exit %d stderr %q", code, stderr)
	}
	if !strings.Contains(out, "hook saw 1 files") {
		t.Errorf("hook should see only non-ignored files:\n%s", out)
	}
}

func TestHookStdinIsTheBriefJSONWithoutNotes(t *testing.T) {
	repo := buildExampleRepo(t)
	plain, _, _ := runCLI(t, "--repo", repo, "--base", "base", "--format", "json")
	out, _, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "json", "--hook", hookArg(t, "echo-stdin"))
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	var withHook struct {
		HookOutput string `json:"hook_output"`
	}
	if err := json.Unmarshal([]byte(out), &withHook); err != nil {
		t.Fatal(err)
	}
	var echoed map[string]json.RawMessage
	if err := json.Unmarshal([]byte(withHook.HookOutput), &echoed); err != nil {
		t.Fatalf("hook stdin is not JSON: %v\n%q", err, withHook.HookOutput)
	}
	var original map[string]json.RawMessage
	if err := json.Unmarshal([]byte(plain), &original); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"range", "totals", "clusters", "flags"} {
		if _, ok := echoed[key]; !ok {
			t.Errorf("stdin lacks key %q", key)
		}
	}
	if string(echoed["totals"]) != string(original["totals"]) {
		t.Errorf("totals differ: %s vs %s", echoed["totals"], original["totals"])
	}
}

func TestHookRunsInRepoDirectory(t *testing.T) {
	repo := buildExampleRepo(t)
	out, _, code := runCLI(t, "--repo", repo, "--base", "base", "--hook", hookArg(t, "print-dir"))
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	want, err := filepath.EvalSymlinks(repo)
	if err != nil {
		t.Fatal(err)
	}
	notes := out[strings.Index(out, "Notes from hook\n")+len("Notes from hook\n"):]
	got, _ := filepath.EvalSymlinks(strings.TrimSpace(notes))
	if got != want {
		t.Errorf("hook cwd = %q, want %q", got, want)
	}
}

func TestFloodingHookIsCappedAndBriefStillRenders(t *testing.T) {
	repo := buildExampleRepo(t)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "json", "--hook", hookArg(t, "flood"))
	if code != 0 {
		t.Fatalf("exit %d stderr %q", code, stderr)
	}
	var doc struct {
		HookOutput string `json:"hook_output"`
		Totals     struct{ Files int }
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.HookOutput) != 64*1024 || doc.Totals.Files != 6 {
		t.Errorf("hook_output len %d, files %d", len(doc.HookOutput), doc.Totals.Files)
	}
}

func TestFailOnRiskExitsOneAndStillShowsHookNotes(t *testing.T) {
	repo := buildExampleRepo(t)
	out, _, code := runCLI(t, "--repo", repo, "--base", "base", "--fail-on-risk", "--hook", hookArg(t, "summarize"))
	if code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.Contains(out, "Notes from hook\nhook saw 6 files") {
		t.Errorf("notes missing:\n%s", out)
	}
}

func TestHookNotesWriteToOutFileNotStdout(t *testing.T) {
	repo := buildExampleRepo(t)
	outFile := filepath.Join(t.TempDir(), "brief.md")
	out, _, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "md", "--out", outFile, "--hook", hookArg(t, "summarize"))
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	written, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(written), "## Notes from hook\n\nhook saw 6 files") {
		t.Errorf("out file lacks notes:\n%s", written)
	}
	if strings.Contains(out, "hook saw") {
		t.Errorf("stdout should not carry notes when --out is set: %q", out)
	}
}

func TestDemoProgramPrintsCountfilesNotes(t *testing.T) {
	cmd := exec.Command("go", "run", "./examples/demo", "-history", "examples/agent-branch.history", "--", "--base", "base", "--hook", "go run ./examples/hooks/countfiles")
	cmd.Dir = "../.."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("demo failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "hook: 6 files in") {
		t.Errorf("demo output lacks hook line:\n%s", out)
	}
}

func TestDemoProgramHandlesStartDirectoryWithSpace(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	spaced := filepath.Join(t.TempDir(), "My Projects")
	if err := os.Symlink(root, spaced); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	cmd := exec.Command("go", "run", "./examples/demo", "-history", "examples/agent-branch.history", "--", "--base", "base", "--hook", "go run ./examples/hooks/countfiles")
	cmd.Dir = spaced
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("demo failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "hook: 6 files in") {
		t.Errorf("demo output lacks hook line when started from a path with a space:\n%s", out)
	}
}
