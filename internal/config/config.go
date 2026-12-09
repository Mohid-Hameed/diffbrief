// Package config loads the per-repository rules from .diffbrief.json.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Names of the risk rules that disable_rules may list.
const (
	RuleTestMissing = "test-missing"
	RuleTestDeleted = "test-deleted"
	RuleNewDep      = "new-dependency"
	RuleCIChanged   = "ci-changed"
	RuleSensitive   = "sensitive-file"
)

// RuleNames lists every rule disable_rules accepts.
var RuleNames = []string{RuleTestMissing, RuleTestDeleted, RuleNewDep, RuleCIChanged, RuleSensitive}

// ManifestNames lists the file names whose dependencies can be read. A
// manifests pattern must end in one of them, otherwise it could never produce
// a new-dependency flag.
var ManifestNames = []string{"go.mod", "package.json", "requirements.txt", "pyproject.toml", "Cargo.toml"}

// FileName is looked up in the repository root when no path is given.
const FileName = ".diffbrief.json"

// Config holds the rules a team can adjust. Keys left out of the JSON file
// keep their defaults; an explicit empty list clears the default.
type Config struct {
	Ignore            []string `json:"ignore"`
	TestPatterns      []string `json:"test_patterns"`
	SourceExtensions  []string `json:"source_extensions"`
	Manifests         []string `json:"manifests"`
	Sensitive         []string `json:"sensitive"`
	CI                []string `json:"ci"`
	DisableRules      []string `json:"disable_rules"`
	CochangeThreshold float64  `json:"cochange_threshold"`
}

// Default returns the built-in rules.
func Default() Config {
	return Config{
		Ignore: []string{},
		TestPatterns: []string{
			"**/*_test.go", "**/test_*.py", "**/*_test.py",
			"**/*.test.ts", "**/*.spec.ts", "**/*.test.js",
		},
		SourceExtensions:  []string{".go", ".py", ".ts", ".js", ".rs", ".java"},
		Manifests:         slices.Clone(ManifestNames),
		Sensitive:         []string{".env", ".env.*", "*.pem", "*.key", "id_rsa*", "*secret*", "**/*secret*/**", "*credentials*", "**/*credentials*/**"},
		CI:                []string{".github/workflows/**", ".circleci/**", ".gitlab-ci.yml", "Jenkinsfile"},
		DisableRules:      []string{},
		CochangeThreshold: 0.5,
	}
}

// Load reads the configuration. With an empty explicitPath it reads
// repoRoot/.diffbrief.json and returns the defaults if that file is absent.
// A path given explicitly must exist.
func Load(repoRoot, explicitPath string) (Config, error) {
	configPath := explicitPath
	if configPath == "" {
		configPath = filepath.Join(repoRoot, FileName)
	}
	content, err := os.ReadFile(configPath)
	if errors.Is(err, fs.ErrNotExist) && explicitPath == "" {
		return Default(), nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	cfg, err := Parse(content)
	if err != nil {
		return Config{}, fmt.Errorf("config %s: %w", configPath, err)
	}
	return cfg, nil
}

// Parse decodes configuration JSON on top of the defaults and rejects
// unknown keys and invalid values.
func Parse(content []byte) (Config, error) {
	// json.Decode treats a top-level null as "leave the struct unchanged",
	// which would silently accept a config that is not an object.
	if bytes.HasPrefix(bytes.TrimSpace(content), []byte("null")) {
		return Config{}, errors.New("config must be a JSON object, got null")
	}
	cfg := Default()
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return Config{}, errors.New("unexpected data after the JSON object")
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Ignored reports whether a path is excluded by the ignore patterns.
func (c Config) Ignored(filePath string) bool {
	return MatchAny(c.Ignore, filePath)
}

func (c Config) validate() error {
	if !(c.CochangeThreshold > 0 && c.CochangeThreshold <= 1) {
		return fmt.Errorf("cochange_threshold must be greater than 0 and at most 1, got %v", c.CochangeThreshold)
	}
	lists := []struct {
		key      string
		patterns []string
	}{
		{"ignore", c.Ignore},
		{"test_patterns", c.TestPatterns},
		{"manifests", c.Manifests},
		{"sensitive", c.Sensitive},
		{"ci", c.CI},
	}
	for _, list := range lists {
		for _, pattern := range list.patterns {
			if err := validatePattern(pattern); err != nil {
				return fmt.Errorf("%s: %w", list.key, err)
			}
		}
	}
	for _, rule := range c.DisableRules {
		if !slices.Contains(RuleNames, rule) {
			return fmt.Errorf("disable_rules: unknown rule %q (known rules: %s)", rule, strings.Join(RuleNames, ", "))
		}
	}
	for _, extension := range c.SourceExtensions {
		if len(extension) < 2 || extension[0] != '.' {
			return fmt.Errorf("source_extensions: %q must start with '.' and name an extension, such as \".go\"", extension)
		}
	}
	for _, pattern := range c.Manifests {
		if !slices.Contains(ManifestNames, path.Base(pattern)) {
			return fmt.Errorf("manifests: %q does not end in a supported file name (%s)", pattern, strings.Join(ManifestNames, ", "))
		}
	}
	return nil
}
