package config

import (
	"fmt"
	"path"
	"strings"
)

// Match reports whether a slash-separated path matches a glob pattern.
// "**" as a whole segment matches any number of directories (including none);
// "*" and "?" match within one segment. A pattern without a slash is compared
// with the base name at any depth, so ".env*" matches "deploy/.env.local".
func Match(pattern, name string) bool {
	if !strings.Contains(pattern, "/") {
		return matchSegment(pattern, path.Base(name))
	}
	return matchSegments(strings.Split(pattern, "/"), strings.Split(name, "/"))
}

// MatchAny reports whether name matches at least one of the patterns.
func MatchAny(patterns []string, name string) bool {
	for _, pattern := range patterns {
		if Match(pattern, name) {
			return true
		}
	}
	return false
}

func matchSegments(pattern, name []string) bool {
	for len(pattern) > 0 {
		if pattern[0] == "**" {
			rest := pattern[1:]
			for skip := 0; skip <= len(name); skip++ {
				if matchSegments(rest, name[skip:]) {
					return true
				}
			}
			return false
		}
		if len(name) == 0 || !matchSegment(pattern[0], name[0]) {
			return false
		}
		pattern, name = pattern[1:], name[1:]
	}
	return len(name) == 0
}

// matchSegment treats a malformed pattern as non-matching; validatePattern
// rejects those when the configuration is loaded.
func matchSegment(pattern, name string) bool {
	matched, err := path.Match(pattern, name)
	return err == nil && matched
}

func validatePattern(pattern string) error {
	if pattern == "" {
		return fmt.Errorf("empty pattern")
	}
	for _, segment := range strings.Split(pattern, "/") {
		if _, err := path.Match(segment, ""); err != nil {
			return fmt.Errorf("pattern %q: %w", pattern, err)
		}
	}
	return nil
}
