package gitx

import (
	"reflect"
	"sort"
	"testing"
)

func TestParseLog(t *testing.T) {
	output := "aaa\x00add api\n\napi/a.go\napi/b.go\n\nbbb\x00merge\n\nccc\x00init: x\n\nREADME.md\n"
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

func TestParseLogEmpty(t *testing.T) {
	got, err := ParseLog("")
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestParseLogErrors(t *testing.T) {
	for _, output := range []string{"stray.go\naaa\x00s\n", "\x00subject\n"} {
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
