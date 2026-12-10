package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHookFlagsWithoutValueAreRejected(t *testing.T) {
	repo := buildExampleRepo(t)
	for _, flagName := range []string{"--hook", "--hook-timeout"} {
		out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", flagName)
		if code != 2 || out != "" || stderr == "" {
			t.Errorf("%s: exit %d stdout %q stderr %q, want exit 2 with message", flagName, code, out, stderr)
		}
	}
}

func TestHookFlagErrorsPrecedeRepoAccess(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent")
	_, stderr, code := runCLI(t, "--repo", missing, "--base", "base", "--hook", " ")
	if code != 2 || !strings.Contains(stderr, "--hook") {
		t.Errorf("exit %d stderr %q, want exit 2 naming --hook", code, stderr)
	}
}

func TestHookTimeoutWithoutUnitIsRejected(t *testing.T) {
	repo := buildExampleRepo(t)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--hook", "x", "--hook-timeout", "30")
	if code != 2 || out != "" || stderr == "" {
		t.Errorf("exit %d stdout %q stderr %q, want exit 2 with message", code, out, stderr)
	}
}

func TestHookPathThatIsADirectoryWarns(t *testing.T) {
	repo := buildExampleRepo(t)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--hook", t.TempDir())
	if code != 0 || !strings.Contains(stderr, "warning") || strings.Contains(out, "Notes from hook") {
		t.Errorf("exit %d stderr %q out:\n%s", code, stderr, out)
	}
}

func TestFailingHookStillWritesOutFile(t *testing.T) {
	repo := buildExampleRepo(t)
	outFile := filepath.Join(t.TempDir(), "brief.md")
	_, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "md", "--out", outFile, "--hook", hookArg(t, "fail"))
	if code != 0 || !strings.Contains(stderr, "warning") {
		t.Fatalf("exit %d stderr %q", code, stderr)
	}
	written, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(written), "Notes from hook") || !strings.Contains(string(written), "base..HEAD") {
		t.Errorf("unexpected out file:\n%s", written)
	}
}

func TestHookWithInvalidUTF8StillYieldsValidJSON(t *testing.T) {
	repo := buildExampleRepo(t)
	out, _, code := runCLI(t, "--repo", repo, "--base", "base", "--format", "json", "--hook", hookArg(t, "emit-invalid-utf8"))
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	var brief struct {
		HookOutput string `json:"hook_output"`
	}
	if err := json.Unmarshal([]byte(out), &brief); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
}
