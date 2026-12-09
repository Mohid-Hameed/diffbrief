package risk

import (
	"reflect"
	"testing"

	"diffbrief/internal/gitx"
)

func TestIsTestFile(t *testing.T) {
	cases := map[string]bool{
		"a/store_test.go":      true,
		"a/test_store.py":      true,
		"a/store_test.py":      true,
		"a/store.test.ts":      true,
		"a/store.spec.ts":      true,
		"a/store.test.js":      true,
		"a/store.go":           false,
		"a/test_store.go":      false,
		"a/testdata.py":        false,
		"a/store.spec.js":      false,
		"a/contest.go":         false,
		"a/tests/helpers.go":   false,
		"a/latest_test.go.txt": false,
	}
	for filePath, want := range cases {
		if got := IsTestFile(filePath); got != want {
			t.Errorf("IsTestFile(%q) = %v, want %v", filePath, got, want)
		}
	}
}

func TestCheck(t *testing.T) {
	file := func(status, filePath string) gitx.ChangedFile {
		return gitx.ChangedFile{Path: filePath, Status: status}
	}
	missing := func(filePath, place string) Flag {
		return Flag{RuleTestMissing, filePath, "changed without a test change in " + place}
	}
	deleted := func(filePath string) Flag {
		return Flag{RuleTestDeleted, filePath, "test file deleted"}
	}

	cases := []struct {
		name  string
		files []gitx.ChangedFile
		want  []Flag
	}{
		{"no files", nil, nil},
		{"source without test", []gitx.ChangedFile{file("M", "internal/api/handler.go")},
			[]Flag{missing("internal/api/handler.go", "internal/api")}},
		{"added source without test", []gitx.ChangedFile{file("A", "pkg/x.py")},
			[]Flag{missing("pkg/x.py", "pkg")}},
		{"source with test in same dir", []gitx.ChangedFile{file("M", "api/h.go"), file("M", "api/h_test.go")}, nil},
		{"test in other dir does not count", []gitx.ChangedFile{file("M", "api/h.go"), file("M", "store/s_test.go")},
			[]Flag{missing("api/h.go", "api")}},
		{"sibling tests dir", []gitx.ChangedFile{file("M", "src/h.py"), file("M", "tests/test_h.py")}, nil},
		{"tests dir inside dir", []gitx.ChangedFile{file("M", "pkg/h.ts"), file("A", "pkg/tests/h.spec.ts")}, nil},
		{"root source", []gitx.ChangedFile{file("M", "main.go")},
			[]Flag{missing("main.go", "the repository root")}},
		{"root source with root test", []gitx.ChangedFile{file("M", "main.go"), file("M", "main_test.go")}, nil},
		{"deleted source is not flagged", []gitx.ChangedFile{file("D", "api/old.go")}, nil},
		{"non-source files are ignored", []gitx.ChangedFile{file("M", "README.md"), file("M", "api/data.json")}, nil},
		{"renamed source", []gitx.ChangedFile{{Path: "b/new.rs", OldPath: "a/old.rs", Status: "R"}},
			[]Flag{missing("b/new.rs", "b")}},
		{"test file alone is fine", []gitx.ChangedFile{file("M", "api/h_test.go")}, nil},
		{"deleted test", []gitx.ChangedFile{file("D", "internal/store/store_test.go")},
			[]Flag{deleted("internal/store/store_test.go")}},
		{"deleted test does not cover source",
			[]gitx.ChangedFile{file("M", "store/s.go"), file("D", "store/s_test.go")},
			[]Flag{deleted("store/s_test.go"), missing("store/s.go", "store")}},
		{"deleted non-test file", []gitx.ChangedFile{file("D", "store/notes.md")}, nil},
		{"sorted by rule then path",
			[]gitx.ChangedFile{file("M", "b/z.go"), file("M", "a/y.go"), file("D", "c/c_test.go"), file("D", "a/a_test.go")},
			[]Flag{
				deleted("a/a_test.go"), deleted("c/c_test.go"),
				missing("a/y.go", "a"), missing("b/z.go", "b"),
			}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Check(tc.files)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Check() = %+v, want %+v", got, tc.want)
			}
		})
	}
}
