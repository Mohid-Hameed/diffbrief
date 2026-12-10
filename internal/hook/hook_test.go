package hook

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestMain doubles as the hook process: tests re-run this test binary with
// HOOK_HELPER set to choose a behavior.
func TestMain(m *testing.M) {
	switch os.Getenv("HOOK_HELPER") {
	case "":
		os.Exit(m.Run())
	case "echo":
		stdin, _ := io.ReadAll(os.Stdin)
		workDir, _ := os.Getwd()
		fmt.Printf("got %d bytes in %s", len(stdin), filepath.Base(workDir))
	case "fail":
		fmt.Fprint(os.Stderr, "boom")
		os.Exit(3)
	case "sleep":
		time.Sleep(time.Minute)
	case "emit-bytes":
		size, _ := strconv.Atoi(os.Getenv("HOOK_BYTES"))
		os.Stdout.Write([]byte(strings.Repeat("a", size)))
	case "emit-unicode":
		os.Stdout.WriteString("héllo wörld ✓\n\tтест\n")
	case "flood":
		chunk := []byte(strings.Repeat("x", 1024))
		for i := 0; i < 200; i++ {
			os.Stdout.Write(chunk)
		}
	}
	os.Exit(0)
}

func helperArgv(t *testing.T, mode string) []string {
	t.Helper()
	t.Setenv("HOOK_HELPER", mode)
	return []string{os.Args[0]}
}

func TestRunPassesInputAndDirAndReturnsStdout(t *testing.T) {
	dir := t.TempDir()
	out, err := Run(context.Background(), helperArgv(t, "echo"), dir, []byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	want := "got 5 bytes in " + filepath.Base(dir)
	if out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestRunNonZeroExitReportsStderr(t *testing.T) {
	_, err := Run(context.Background(), helperArgv(t, "fail"), t.TempDir(), nil)
	if err == nil {
		t.Fatal("expected error")
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 3 {
		t.Errorf("want exit code 3 in error chain, got %v", err)
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Errorf("error should include stderr: %v", err)
	}
}

func TestRunTimeoutKillsCommand(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := Run(ctx, helperArgv(t, "sleep"), t.TempDir(), nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("want deadline exceeded, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Errorf("took %v, command was not killed", elapsed)
	}
}

func TestRunCapsOutput(t *testing.T) {
	out, err := Run(context.Background(), helperArgv(t, "flood"), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != MaxOutputBytes {
		t.Errorf("len = %d, want %d", len(out), MaxOutputBytes)
	}
}

func TestRunRejectsEmptyCommand(t *testing.T) {
	for _, argv := range [][]string{nil, {}, {""}} {
		if _, err := Run(context.Background(), argv, t.TempDir(), nil); err == nil {
			t.Errorf("argv %q: expected error", argv)
		}
	}
}

func TestRunMissingExecutable(t *testing.T) {
	_, err := Run(context.Background(), []string{"diffbrief-no-such-hook"}, t.TempDir(), nil)
	if err == nil {
		t.Fatal("expected error")
	}
}
