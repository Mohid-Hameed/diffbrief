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
		{"plain", "3\t1\tmain.go\n", []ChangedFile{{Path: "main.go", Added: 3, Deleted: 1}}},
		{"binary", "-\t-\tlogo.png\n", []ChangedFile{{Path: "logo.png", Binary: true}}},
		{"whole path rename", "0\t0\told.go => new.go\n", []ChangedFile{{OldPath: "old.go", Path: "new.go"}}},
		{"braced rename", "2\t2\tsrc/{old => new}/main.go\n", []ChangedFile{{OldPath: "src/old/main.go", Path: "src/new/main.go", Added: 2, Deleted: 2}}},
		{"rename into subdir", "0\t0\t{ => pkg}/a.go\n", []ChangedFile{{OldPath: "a.go", Path: "pkg/a.go"}}},
		{"rename out of subdir", "1\t0\tpkg/{sub => }/a.go\n", []ChangedFile{{OldPath: "pkg/sub/a.go", Path: "pkg/a.go", Added: 1}}},
		{"path with spaces", "1\t1\tdocs/my file.md\n", []ChangedFile{{Path: "docs/my file.md", Added: 1, Deleted: 1}}},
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
	for _, output := range []string{"3\tmain.go\n", "x\t1\tmain.go\n", "1\ty\tmain.go\n"} {
		if _, err := ParseNumstat(output); err == nil {
			t.Errorf("ParseNumstat(%q) succeeded, want error", output)
		}
	}
}

func TestParseNameStatus(t *testing.T) {
	output := strings.Join([]string{
		"A\tnew.go",
		"M\tinternal/a.go",
		"D\told_test.go",
		"R100\tbefore.go\tafter.go",
		"R087\tpkg/x.go\tlib/x.go",
		"T\tlink",
		"",
	}, "\n")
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
	for _, output := range []string{"M\n", "R100\tonly-one\n", "M\ta\tb\n", "\tpath\n"} {
		if _, err := ParseNameStatus(output); err == nil {
			t.Errorf("ParseNameStatus(%q) succeeded, want error", output)
		}
	}
}
