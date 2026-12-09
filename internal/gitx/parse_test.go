package gitx

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseNumstat(t *testing.T) {
	tests := []struct {
		name   string
		output string
		want   []ChangedFile
	}{
		{"empty", "", nil},
		{"plain", "3\t1\tmain.go\x00", []ChangedFile{{Path: "main.go", Added: 3, Deleted: 1}}},
		{"binary", "-\t-\tlogo.png\x00", []ChangedFile{{Path: "logo.png", Binary: true}}},
		{"rename", "2\t2\t\x00src/old/main.go\x00src/new/main.go\x00", []ChangedFile{{OldPath: "src/old/main.go", Path: "src/new/main.go", Added: 2, Deleted: 2}}},
		{"rename then plain", "0\t0\t\x00a.go\x00b.go\x001\t0\tc.go\x00", []ChangedFile{{OldPath: "a.go", Path: "b.go"}, {Path: "c.go", Added: 1}}},
		{"path with spaces", "1\t1\tdocs/my file.md\x00", []ChangedFile{{Path: "docs/my file.md", Added: 1, Deleted: 1}}},
		{"arrow and braces in name", "1\t0\ta => {b}.txt\x00", []ChangedFile{{Path: "a => {b}.txt", Added: 1}}},
		{"tab and quote in name", "1\t0\ta\tb\"c.txt\x00", []ChangedFile{{Path: "a\tb\"c.txt", Added: 1}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ParseNumstat(test.output)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("got %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestParseNumstatErrors(t *testing.T) {
	for _, output := range []string{"3\tmain.go\x00", "x\t1\tmain.go\x00", "1\ty\tmain.go\x00", "0\t0\t\x00old.go\x00"} {
		if _, err := ParseNumstat(output); err == nil {
			t.Errorf("ParseNumstat(%q) succeeded, want error", output)
		}
	}
}

func TestParseNameStatus(t *testing.T) {
	output := strings.Join([]string{
		"A", "new.go",
		"M", "internal/a.go",
		"D", "old_test.go",
		"R100", "before.go", "after.go",
		"R087", "pkg/x.go", "lib/x.go",
		"T", "link",
		"",
	}, "\x00")
	want := []ChangedFile{
		{Path: "new.go", Status: "A"},
		{Path: "internal/a.go", Status: "M"},
		{Path: "old_test.go", Status: "D"},
		{OldPath: "before.go", Path: "after.go", Status: "R"},
		{OldPath: "pkg/x.go", Path: "lib/x.go", Status: "R"},
		{Path: "link", Status: "T"},
	}
	got, err := ParseNameStatus(output)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseNameStatusErrors(t *testing.T) {
	for _, output := range []string{"M\x00", "R100\x00only-one\x00", "\x00path\x00"} {
		if _, err := ParseNameStatus(output); err == nil {
			t.Errorf("ParseNameStatus(%q) succeeded, want error", output)
		}
	}
}
