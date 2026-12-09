package config

import (
	"strings"
	"testing"
)

func TestMatchEdgeCases(t *testing.T) {
	cases := []struct {
		pattern, name string
		want          bool
	}{
		{"a/**/b", "a/b", true},
		{"a/**/b", "a/x/y/z/b", true},
		{"a/**/**/b", "a/b", true},
		{"**/x", "x", true},
		{"**/*.pb.go", "api.pb.go", true},
		{"docs/**", "docs/a/b/c.md", true},
		{"docs/**", "other/docs/a.md", false},
		{"docs/*.md", "docs/sub/a.md", false},
		{"*.go", "pkg/deep/x.go", true},
		{"caf?.txt", "données/café.txt", true},
		{"my docs/**", "my docs/read me.md", true},
		{"docs/**", "docs/line\nbreak.md", true},
		{"**/[ab]*.txt", "x/y/b1.txt", true},
		{"**/[ab]*.txt", "x/y/c1.txt", false},
	}
	for _, tc := range cases {
		if got := Match(tc.pattern, tc.name); got != tc.want {
			t.Errorf("Match(%q, %q) = %v, want %v", tc.pattern, tc.name, got, tc.want)
		}
	}
}

func TestParseRejectsMalformedInput(t *testing.T) {
	cases := map[string]string{
		"empty input":       ``,
		"array":             `[]`,
		"trailing object":   `{} {}`,
		"zero threshold":    `{"cochange_threshold": 0}`,
		"negative":          `{"cochange_threshold": -0.1}`,
		"above one":         `{"cochange_threshold": 1.0000001}`,
		"string threshold":  `{"cochange_threshold": "0.5"}`,
		"bad ignore glob":   `{"ignore": ["["]}`,
		"bad nested glob":   `{"ci": ["a/["]}`,
		"empty pattern":     `{"sensitive": [""]}`,
		"trailing escape":   `{"manifests": ["docs\\"]}`,
		"scalar list":       `{"ignore": "docs/**"}`,
		"later unknown key": `{"ignore": [], "zzz_key": 1}`,
	}
	for name, content := range cases {
		if _, err := Parse([]byte(content)); err == nil {
			t.Errorf("%s: Parse(%q) succeeded", name, content)
		}
	}
	if _, err := Parse([]byte(`{"ignore": [], "zzz_key": 1}`)); err == nil || !strings.Contains(err.Error(), "zzz_key") {
		t.Errorf("error should name the key, got %v", err)
	}
}

func TestParseAcceptsBoundaryValues(t *testing.T) {
	for _, content := range []string{
		`{"cochange_threshold": 1}`,
		`{"cochange_threshold": 1e-9}`,
		`{"ignore": null}`,
		`{"cochange_threshold": null}`,
		"  {\n}\n\n",
	} {
		cfg, err := Parse([]byte(content))
		if err != nil {
			t.Errorf("Parse(%q): %v", content, err)
			continue
		}
		if cfg.Ignored("anything/at/all.go") {
			t.Errorf("Parse(%q) ignores files without ignore patterns", content)
		}
	}
}
