package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestMatch(t *testing.T) {
	tests := []struct {
		pattern, name string
		want          bool
	}{
		{"vendor/**", "vendor/a/b.go", true},
		{"vendor/**", "vendor/b.go", true},
		{"vendor/**", "src/vendor/b.go", false},
		{"**/*.pb.go", "api/v1/x.pb.go", true},
		{"**/*.pb.go", "x.pb.go", true},
		{"**/*.pb.go", "api/x.go", false},
		{"**/*_test.go", "internal/a/a_test.go", true},
		{"tests/**", "tests/unit/a.py", true},
		{"tests/**", "tests", true},
		{"tests/**", "mytests/a.py", false},
		{"a/**/z", "a/z", true},
		{"a/**/z", "a/b/c/z", true},
		{"a/**/z", "a/b/c/y", false},
		{"a/*/z", "a/b/c/z", false},
		{"a/*/z", "a/b/z", true},
		{"**", "any/thing/at/all", true},
		{".env*", ".env", true},
		{".env*", "deploy/.env.local", true},
		{".env*", "env.txt", false},
		{"go.mod", "sub/go.mod", true},
		{"go.mod", "go.modx", false},
		{"docs/**", "docs/readme.md", true},
		{"docs/*.md", "docs/a/readme.md", false},
		{"file?.txt", "file1.txt", true},
		{"file?.txt", "file12.txt", false},
		{"[", "a", false},
	}
	for _, test := range tests {
		if got := Match(test.pattern, test.name); got != test.want {
			t.Errorf("Match(%q, %q) = %v, want %v", test.pattern, test.name, got, test.want)
		}
	}
}

func TestMatchAny(t *testing.T) {
	patterns := []string{"vendor/**", "*.pem"}
	if !MatchAny(patterns, "keys/a.pem") || MatchAny(patterns, "src/a.go") || MatchAny(nil, "a") {
		t.Error("MatchAny gave the wrong answer")
	}
}

func TestParseKeepsDefaultsForMissingKeys(t *testing.T) {
	cfg, err := Parse([]byte(`{"ignore": ["docs/**"], "disable_rules": ["ci-changed"]}`))
	if err != nil {
		t.Fatal(err)
	}
	want := Default()
	want.Ignore = []string{"docs/**"}
	want.DisableRules = []string{"ci-changed"}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("got %+v, want %+v", cfg, want)
	}
}

func TestParseEmptyListClearsDefault(t *testing.T) {
	cfg, err := Parse([]byte(`{"sensitive": [], "cochange_threshold": 0.25}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Sensitive) != 0 || cfg.CochangeThreshold != 0.25 {
		t.Errorf("got sensitive=%v threshold=%v", cfg.Sensitive, cfg.CochangeThreshold)
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct{ name, input, want string }{
		{"unknown key", `{"ignroe": []}`, "ignroe"},
		{"wrong type", `{"ignore": "docs"}`, "ignore"},
		{"trailing data", `{} {}`, "unexpected data"},
		{"not json", `nope`, "invalid character"},
		{"zero threshold", `{"cochange_threshold": 0}`, "cochange_threshold"},
		{"threshold above one", `{"cochange_threshold": 1.5}`, "cochange_threshold"},
		{"bad glob", `{"ignore": ["[a"]}`, "ignore"},
		{"misspelled rule", `{"disable_rules": ["ci-change"]}`, `"ci-change"`},
		{"extension without dot", `{"source_extensions": ["go"]}`, `"go"`},
		{"empty extension", `{"source_extensions": [""]}`, "source_extensions"},
		{"lone dot extension", `{"source_extensions": ["."]}`, "source_extensions"},
		{"manifest without parser", `{"manifests": ["requirements-dev.txt"]}`, "requirements-dev.txt"},
		{"empty glob", `{"ci": [""]}`, "empty pattern"},
	}
	for _, test := range tests {
		_, err := Parse([]byte(test.input))
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: error = %v, want it to contain %q", test.name, err, test.want)
		}
	}
}

func TestLoad(t *testing.T) {
	root := t.TempDir()

	cfg, err := Load(root, "")
	if err != nil || !reflect.DeepEqual(cfg, Default()) {
		t.Fatalf("missing file: cfg=%+v err=%v, want defaults", cfg, err)
	}

	if err := os.WriteFile(filepath.Join(root, FileName), []byte(`{"ignore": ["docs/**"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load(root, "")
	if err != nil || !cfg.Ignored("docs/a.md") || cfg.Ignored("src/a.go") {
		t.Fatalf("repo file: cfg=%+v err=%v", cfg, err)
	}

	other := filepath.Join(t.TempDir(), "other.json")
	if err := os.WriteFile(other, []byte(`{"bogus": 1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err = Load(root, other); err == nil || !strings.Contains(err.Error(), "bogus") || !strings.Contains(err.Error(), other) {
		t.Errorf("explicit file with unknown key: err = %v", err)
	}

	if _, err = Load(root, filepath.Join(root, "absent.json")); err == nil {
		t.Error("explicit path that does not exist must fail")
	}
}
