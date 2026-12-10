package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func buildHook(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "countfiles")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	return binary
}

func TestMalformedInputFailsWithMessageAndNoStdout(t *testing.T) {
	binary := buildHook(t)
	for name, input := range map[string]string{
		"empty":      "",
		"truncated":  `{"version": 1, "totals": {"files": 3`,
		"not json":   "hello",
		"wrong type": `{"version": 1, "totals": {"files": "many"}}`,
		"version 2":  `{"version": 2, "totals": {"files": 1}, "clusters": []}`,
		"no version": `{"totals": {"files": 1}, "clusters": []}`,
	} {
		cmd := exec.Command(binary)
		cmd.Stdin = strings.NewReader(input)
		var stdout, stderr strings.Builder
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		if _, isExit := err.(*exec.ExitError); !isExit {
			t.Errorf("%s: err = %v, want non-zero exit", name, err)
		}
		if stdout.Len() != 0 || !strings.HasPrefix(stderr.String(), "countfiles:") || strings.Contains(stderr.String(), "goroutine") {
			t.Errorf("%s: stdout %q stderr %q", name, stdout.String(), stderr.String())
		}
	}
}

func TestValidInputPrintsSummary(t *testing.T) {
	cmd := exec.Command(buildHook(t))
	cmd.Stdin = strings.NewReader(`{"version":1,"totals":{"files":6},"clusters":[{},{}]}`)
	cmd.Env = os.Environ()
	out, err := cmd.Output()
	if err != nil || string(out) != "hook: 6 files in 2 clusters\n" {
		t.Errorf("out %q err %v", out, err)
	}
}
