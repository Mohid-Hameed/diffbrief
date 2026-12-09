package cli

import (
	"strings"
	"testing"
)

func TestExplicitEmptyHeadIsRejected(t *testing.T) {
	repo := buildRepo(t, misuseHistory)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--head", "")
	if code == 0 || out != "" {
		t.Fatalf("code=%d stdout=%q", code, out)
	}
	if !strings.Contains(stderr, "head") {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestNonBooleanFailOnRiskValueIsRejected(t *testing.T) {
	repo := buildRepo(t, misuseHistory)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--fail-on-risk=maybe")
	if code != 2 || out != "" {
		t.Fatalf("code=%d stdout=%q", code, out)
	}
	if !strings.Contains(stderr, "fail-on-risk") {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestFailOnRiskWithUnknownBaseReportsRef(t *testing.T) {
	repo := buildRepo(t, misuseHistory)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "no-such-ref", "--fail-on-risk")
	if code == 0 || out != "" || !strings.Contains(stderr, "no-such-ref") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, stderr)
	}
}

func TestFlagNameAsBaseValueIsRejected(t *testing.T) {
	repo := buildRepo(t, misuseHistory)
	out, _, code := runCLI(t, "--repo", repo, "--base", "--fail-on-risk")
	if code == 0 {
		t.Fatalf("exit 0; stdout:\n%s", out)
	}
}
