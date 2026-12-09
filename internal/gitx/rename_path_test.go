package gitx

import "testing"

func TestExpandRenamePathBoundaries(t *testing.T) {
	cases := []struct{ spec, oldPath, newPath string }{
		{"{a => }/x.go", "a/x.go", "x.go"},
		{"a/{ => b}/x.go", "a/x.go", "a/b/x.go"},
		{"dir/{old.go => new.go}", "dir/old.go", "dir/new.go"},
		{"{a}.txt", "", "{a}.txt"},
		{"résumé {old => nouveau}.md", "résumé old.md", "résumé nouveau.md"},
	}
	for _, tc := range cases {
		oldPath, newPath := expandRenamePath(tc.spec)
		if oldPath != tc.oldPath || newPath != tc.newPath {
			t.Errorf("%q -> (%q, %q), want (%q, %q)", tc.spec, oldPath, newPath, tc.oldPath, tc.newPath)
		}
	}
}
