package gitx

import (
	"reflect"
	"sort"
	"testing"
)

func TestParseLog(t *testing.T) {
	output := "\x01aaa\x00add api\n\x00api/a.go\x00api/b.go\x00\x00\x01bbb\x00merge\x00\x01ccc\x00init: x\n\x00README.md\x00"
	got, err := ParseLog(output)
	if err != nil {
		t.Fatal(err)
	}
	want := []Commit{
		{Hash: "aaa", Subject: "add api", Files: []string{"api/a.go", "api/b.go"}},
		{Hash: "bbb", Subject: "merge"},
		{Hash: "ccc", Subject: "init: x", Files: []string{"README.md"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseLogKeepsSpecialPathsVerbatim(t *testing.T) {
	output := "\x01aaa\x00s\n\x00a\"b.go\x00tab\there.go\x00line\nbreak.go\x00"
	got, err := ParseLog(output)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a\"b.go", "tab\there.go", "line\nbreak.go"}
	if len(got) != 1 || !reflect.DeepEqual(got[0].Files, want) {
		t.Fatalf("got %+v, want files %q", got, want)
	}
}

func TestParseLogEmpty(t *testing.T) {
	got, err := ParseLog("")
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestParseLogErrors(t *testing.T) {
	for _, output := range []string{"stray.go\x00\x01aaa\x00s\n", "\x01\x00subject\n"} {
		if _, err := ParseLog(output); err == nil {
			t.Errorf("ParseLog(%q) succeeded, want error", output)
		}
	}
}

func TestLogBeforeListsHistoryBeforeBase(t *testing.T) {
	repo := buildRepo(t, rangeHistory)
	commits, err := LogBefore(repo, "base", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(commits) != 1 || commits[0].Subject != "initial" {
		t.Fatalf("got %+v, want only the initial commit", commits)
	}
	want := []string{"edit.txt", "keep.txt", "moved.txt", "store/store.go", "store/store_test.go"}
	files := append([]string(nil), commits[0].Files...)
	sort.Strings(files)
	if !reflect.DeepEqual(files, want) {
		t.Fatalf("files = %v, want %v", files, want)
	}
}

func TestLogBeforeLimitsAndOrdersNewestFirst(t *testing.T) {
	repo := buildRepo(t, rangeHistory)
	commits, err := LogBefore(repo, "HEAD", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(commits) != 1 || commits[0].Subject != "agent work" {
		t.Fatalf("got %+v, want only 'agent work'", commits)
	}
	if none, err := LogBefore(repo, "HEAD", 0); err != nil || none != nil {
		t.Fatalf("n=0: got %v, %v", none, err)
	}
}

func TestLogBeforeReturnsSpecialPathsUnquoted(t *testing.T) {
	repo := buildRepo(t, "-- commit: odd --\n-- file: a\"b.go --\nx\n-- file: tab\there.go --\ny\n-- file: dir/ünï.go --\nz\n-- commit: next --\n-- file: a\"b.go --\nx2\n")
	commits, err := LogBefore(repo, "HEAD", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(commits) != 2 || commits[0].Subject != "next" || !reflect.DeepEqual(commits[0].Files, []string{"a\"b.go"}) {
		t.Fatalf("got %+v", commits)
	}
	files := append([]string(nil), commits[1].Files...)
	sort.Strings(files)
	want := []string{"a\"b.go", "dir/ünï.go", "tab\there.go"}
	if !reflect.DeepEqual(files, want) {
		t.Fatalf("files = %q, want %q", files, want)
	}
}

func TestLogBeforeRejectsBadInput(t *testing.T) {
	repo := buildRepo(t, rangeHistory)
	if _, err := LogBefore(repo, "--output=x", 5); err == nil {
		t.Error("option-like base accepted")
	}
	if _, err := LogBefore(repo, "base", -1); err == nil {
		t.Error("negative n accepted")
	}
	if _, err := LogBefore(repo, "nosuchref", 5); err == nil {
		t.Error("unknown ref accepted")
	}
}
