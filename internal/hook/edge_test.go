package hook

import (
	"context"
	"strconv"
	"strings"
	"testing"
)

func TestOutputExactlyAtCapIsKeptWhole(t *testing.T) {
	t.Setenv("HOOK_BYTES", strconv.Itoa(MaxOutputBytes))
	out, err := Run(context.Background(), helperArgv(t, "emit-bytes"), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != MaxOutputBytes {
		t.Errorf("len = %d, want %d", len(out), MaxOutputBytes)
	}
}

func TestOutputOneByteOverCapIsTruncated(t *testing.T) {
	t.Setenv("HOOK_BYTES", strconv.Itoa(MaxOutputBytes+1))
	out, err := Run(context.Background(), helperArgv(t, "emit-bytes"), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != MaxOutputBytes {
		t.Errorf("len = %d, want %d", len(out), MaxOutputBytes)
	}
}

func TestEmptyOutputIsNotAnError(t *testing.T) {
	t.Setenv("HOOK_BYTES", "0")
	out, err := Run(context.Background(), helperArgv(t, "emit-bytes"), t.TempDir(), nil)
	if err != nil || out != "" {
		t.Errorf("out %q err %v, want empty and nil", out, err)
	}
}

func TestLargeInputToHookThatIgnoresStdinSucceeds(t *testing.T) {
	t.Setenv("HOOK_BYTES", "3")
	input := []byte(strings.Repeat("x", 4<<20))
	out, err := Run(context.Background(), helperArgv(t, "emit-bytes"), t.TempDir(), input)
	if err != nil || out != "aaa" {
		t.Errorf("out %q err %v, want aaa and nil", out, err)
	}
}

func TestUnicodeOutputIsPreservedByteForByte(t *testing.T) {
	out, err := Run(context.Background(), helperArgv(t, "emit-unicode"), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := "héllo wörld ✓\n\tтест\n"; out != want {
		t.Errorf("out = %q, want %q", out, want)
	}
}
