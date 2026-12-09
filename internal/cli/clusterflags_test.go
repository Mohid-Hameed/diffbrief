package cli

import (
	"strings"
	"testing"
)

func TestMalformedClusterFlagValuesAreRejected(t *testing.T) {
	for _, args := range [][]string{
		{"--history", "abc"},
		{"--history", "1.5"},
		{"--history", ""},
		{"--cochange", "abc"},
		{"--cochange", "NaN"},
		{"--cochange", "-0.5"},
		{"--cochange", "Inf"},
		{"--cochange", ""},
	} {
		out, stderr, code := runCLI(t, append([]string{"--base", "base"}, args...)...)
		if code != 2 {
			t.Errorf("%v: code %d, want 2 (stdout %q)", args, code, out)
		}
		if stderr == "" || out != "" {
			t.Errorf("%v: stderr %q stdout %q", args, stderr, out)
		}
	}
}

func TestClusterFlagErrorsPrecedeRepoAccess(t *testing.T) {
	_, stderr, code := runCLI(t, "--repo", "/nonexistent/dir", "--base", "base", "--cochange", "2")
	if code != 2 || !strings.Contains(stderr, "--cochange") {
		t.Errorf("code %d, stderr %q", code, stderr)
	}
}

func TestHugeAndZeroHistorySucceed(t *testing.T) {
	repo := buildExampleRepo(t)
	for _, n := range []string{"0", "1", "999999999"} {
		out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--history", n)
		if code != 0 || !strings.Contains(out, "Cluster 1:") {
			t.Errorf("--history %s: code %d stderr %q out %q", n, code, stderr, out)
		}
	}
}

func TestNonCommitBaseFailsWithoutOutput(t *testing.T) {
	repo := buildExampleRepo(t)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "HEAD^{tree}")
	if code == 0 || out != "" || !strings.HasPrefix(stderr, "diffbrief:") {
		t.Errorf("code %d out %q stderr %q", code, out, stderr)
	}
}

func TestLastRepeatedCochangeValueIsValidated(t *testing.T) {
	repo := buildExampleRepo(t)
	_, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--cochange", "0.5", "--cochange", "0")
	if code != 2 || !strings.Contains(stderr, "--cochange") {
		t.Errorf("code %d stderr %q", code, stderr)
	}
}
