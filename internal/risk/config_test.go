package risk

import (
	"reflect"
	"testing"

	"diffbrief/internal/config"
	"diffbrief/internal/gitx"
)

func ruleNames(flags []Flag) []string {
	var names []string
	for _, flag := range flags {
		names = append(names, flag.Rule)
	}
	return names
}

func TestDisabledRuleDoesNotFire(t *testing.T) {
	cfg := config.Default()
	cfg.DisableRules = []string{RuleCIChanged}
	files := []gitx.ChangedFile{
		{Path: ".github/workflows/ci.yml", Status: "M"},
		{Path: ".env", Status: "A"},
	}
	got := ruleNames(CheckConfig(cfg, files, nil))
	if want := []string{RuleSensitive}; !reflect.DeepEqual(got, want) {
		t.Errorf("rules = %v, want %v", got, want)
	}
}

func TestCustomTestPatternsReplaceDefaults(t *testing.T) {
	cfg := config.Default()
	cfg.TestPatterns = []string{"spec/**"}
	files := []gitx.ChangedFile{
		{Path: "lib/a.go", Status: "M"},
		{Path: "lib/b_test.go", Status: "D"},
	}
	flags := CheckConfig(cfg, files, nil)
	if got, want := ruleNames(flags), []string{RuleTestMissing}; !reflect.DeepEqual(got, want) {
		t.Fatalf("rules = %v, want %v", got, want)
	}
	if flags[0].Path != "lib/a.go" {
		t.Errorf("flagged %s, want lib/a.go", flags[0].Path)
	}
}

func TestCustomSourceExtensions(t *testing.T) {
	cfg := config.Default()
	cfg.SourceExtensions = []string{".rb"}
	files := []gitx.ChangedFile{{Path: "app/a.rb", Status: "M"}, {Path: "app/a.go", Status: "M"}}
	flags := CheckConfig(cfg, files, nil)
	if len(flags) != 1 || flags[0].Path != "app/a.rb" {
		t.Errorf("flags = %+v, want only app/a.rb", flags)
	}
}

func TestCustomSensitiveAndCIPatterns(t *testing.T) {
	cfg := config.Default()
	cfg.Sensitive = []string{"*.token"}
	cfg.CI = []string{"build/**"}
	files := []gitx.ChangedFile{
		{Path: "x/api.TOKEN", Status: "A"},
		{Path: "build/run.sh", Status: "M"},
		{Path: ".env", Status: "A"},
		{Path: ".github/workflows/ci.yml", Status: "M"},
	}
	got := ruleNames(CheckConfig(cfg, files, nil))
	if want := []string{RuleCIChanged, RuleSensitive}; !reflect.DeepEqual(got, want) {
		t.Errorf("rules = %v, want %v", got, want)
	}
}

func TestManifestListLimitsDependencyCheck(t *testing.T) {
	diff := "@@ -1,1 +1,2 @@\n a\n+requests\n"
	file := gitx.ChangedFile{Path: "requirements.txt", Status: "M"}

	cfg := config.Default()
	cfg.Manifests = []string{"go.mod"}
	if NeedsDiffConfig(cfg, file) {
		t.Error("requirements.txt should not need a diff when not listed")
	}
	if flags := CheckConfig(cfg, []gitx.ChangedFile{file}, map[string]string{file.Path: diff}); len(flags) != 0 {
		t.Errorf("flags = %+v, want none", flags)
	}

	cfg = config.Default()
	cfg.DisableRules = []string{RuleNewDep}
	if NeedsDiffConfig(cfg, file) {
		t.Error("diff should not be needed when new-dependency is disabled")
	}
}

var defaults = config.Default()

func TestEveryManifestNameHasParser(t *testing.T) {
	for _, name := range config.ManifestNames {
		if _, ok := manifestParsers[name]; !ok {
			t.Errorf("config.ManifestNames lists %q but risk has no parser for it", name)
		}
	}
	if len(manifestParsers) != len(config.ManifestNames) {
		t.Errorf("risk has %d parsers, config lists %d names", len(manifestParsers), len(config.ManifestNames))
	}
}

func TestDirectoryNamedSecretsIsSensitive(t *testing.T) {
	flags := CheckConfig(defaults, []gitx.ChangedFile{{Path: "Secrets/db.txt", Status: "A"}}, nil)
	if len(flags) != 1 || flags[0].Rule != RuleSensitive {
		t.Errorf("flags = %+v, want one sensitive-file flag", flags)
	}
}
