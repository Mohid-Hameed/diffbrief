package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

// TestMain doubles as the hook process: tests set HOOK_HELPER and pass
// os.Args[0] as the --hook command.
func TestMain(m *testing.M) {
	switch os.Getenv("HOOK_HELPER") {
	case "":
		os.Exit(m.Run())
	case "summarize":
		var doc struct {
			Totals struct{ Files int }
		}
		stdin, _ := io.ReadAll(os.Stdin)
		if err := json.Unmarshal(stdin, &doc); err != nil {
			fmt.Fprint(os.Stderr, err)
			os.Exit(4)
		}
		fmt.Printf("hook saw %d files\n", doc.Totals.Files)
	case "emit-unicode":
		io.Copy(io.Discard, os.Stdin)
		fmt.Print("héllo wörld ✓\n\t\"quoted\" тест\n")
	case "emit-invalid-utf8":
		io.Copy(io.Discard, os.Stdin)
		os.Stdout.Write([]byte("bad \xff\xfe bytes\n"))
	case "echo-stdin":
		io.Copy(os.Stdout, os.Stdin)
	case "print-dir":
		wd, _ := os.Getwd()
		fmt.Print(wd)
	case "flood":
		io.Copy(io.Discard, os.Stdin)
		os.Stdout.Write([]byte(strings.Repeat("x", 200*1024)))
	case "fail":
		fmt.Fprint(os.Stderr, "boom")
		os.Exit(3)
	case "sleep":
		time.Sleep(time.Minute)
	}
	os.Exit(0)
}

func hookArg(t *testing.T, mode string) string {
	t.Helper()
	t.Setenv("HOOK_HELPER", mode)
	return os.Args[0]
}

func TestHookNotesAppearInEveryFormat(t *testing.T) {
	repo := buildExampleRepo(t)
	hook := hookArg(t, "summarize")
	for format, want := range map[string]string{
		"text": "\nNotes from hook\nhook saw 6 files\n",
		"md":   "\n## Notes from hook\n\nhook saw 6 files\n",
		"json": `"hook_output": "hook saw 6 files\n"`,
	} {
		out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--format", format, "--hook", hook)
		if code != 0 || stderr != "" {
			t.Fatalf("%s: exit %d stderr %q", format, code, stderr)
		}
		if !strings.Contains(out, want) {
			t.Errorf("%s: output lacks %q:\n%s", format, want, out)
		}
	}
}

func TestFailingHookWarnsAndKeepsBrief(t *testing.T) {
	repo := buildExampleRepo(t)
	plain, _, _ := runCLI(t, "--repo", repo, "--base", "base")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--hook", hookArg(t, "fail"))
	if code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	if out != plain {
		t.Errorf("brief changed after hook failure:\n%s", out)
	}
	if !strings.Contains(stderr, "warning") || !strings.Contains(stderr, "boom") {
		t.Errorf("stderr = %q, want warning with hook stderr", stderr)
	}
}

func TestHookTimeoutWarnsAndKeepsExitCode(t *testing.T) {
	repo := buildExampleRepo(t)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--fail-on-risk",
		"--hook", hookArg(t, "sleep"), "--hook-timeout", "200ms")
	if code != 1 {
		t.Fatalf("exit %d, want 1 from --fail-on-risk", code)
	}
	if strings.Contains(out, "Notes from hook") || !strings.Contains(out, "Risk flags") {
		t.Errorf("unexpected output:\n%s", out)
	}
	if !strings.Contains(stderr, "warning") || !strings.Contains(stderr, "deadline exceeded") {
		t.Errorf("stderr = %q, want timeout warning", stderr)
	}
}

func TestMissingHookCommandWarns(t *testing.T) {
	repo := buildExampleRepo(t)
	_, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--hook", "no-such-diffbrief-hook")
	if code != 0 || !strings.Contains(stderr, "warning") {
		t.Errorf("exit %d stderr %q, want warning and exit 0", code, stderr)
	}
}

func TestHookSplitsOnAnyWhitespaceRun(t *testing.T) {
	repo := buildExampleRepo(t)
	hook := hookArg(t, "summarize")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--hook", " \t"+hook+" \t ")
	if code != 0 || stderr != "" || !strings.Contains(out, "hook saw 6 files") {
		t.Errorf("exit %d stderr %q out:\n%s", code, stderr, out)
	}
}

func TestHookUnicodeAndQuotesSurviveJSONRoundTrip(t *testing.T) {
	repo := buildExampleRepo(t)
	out, _, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "json", "--hook", hookArg(t, "emit-unicode"))
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	var brief struct {
		HookOutput string `json:"hook_output"`
	}
	if err := json.Unmarshal([]byte(out), &brief); err != nil {
		t.Fatal(err)
	}
	if want := "héllo wörld ✓\n\t\"quoted\" тест\n"; brief.HookOutput != want {
		t.Errorf("hook_output = %q, want %q", brief.HookOutput, want)
	}
}

func TestJSONHookOutputIsEmptyWithoutHook(t *testing.T) {
	repo := buildExampleRepo(t)
	out, _, _ := runCLI(t, "--repo", repo, "--base", "base", "--format", "json")
	if !strings.Contains(out, `"hook_output": ""`) {
		t.Errorf("missing empty hook_output:\n%s", out)
	}
}

func TestBadHookFlagsAreRejected(t *testing.T) {
	repo := buildExampleRepo(t)
	for _, args := range [][]string{
		{"--hook", ""},
		{"--hook", "   "},
		{"--hook", "x", "--hook-timeout", "0s"},
		{"--hook", "x", "--hook-timeout", "-1s"},
		{"--hook", "x", "--hook-timeout", "soon"},
	} {
		out, _, code := runCLI(t, append([]string{"--repo", repo, "--base", "base"}, args...)...)
		if code != 2 || out != "" {
			t.Errorf("%v: exit %d stdout %q, want exit 2 and no output", args, code, out)
		}
	}
}
