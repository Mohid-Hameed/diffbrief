package risk

import (
	"path"
	"regexp"
	"strings"

	"diffbrief/internal/config"
)

// addedRequirement is a requirement line that a diff adds to a manifest.
type addedRequirement struct {
	name string
	line string
}

// namesByLine returns, for each line of a manifest, the dependencies it
// declares. Most formats declare one per line; an inline TOML array can
// declare several.
type namesByLine func(lines []string) [][]string

var manifestParsers = map[string]namesByLine{
	"go.mod":           onePerLine(goModNames),
	"package.json":     onePerLine(packageJSONNames),
	"requirements.txt": onePerLine(requirementsNames),
	"pyproject.toml":   tomlNames,
	"Cargo.toml":       tomlNames,
}

// onePerLine adapts a parser that reports at most one name per line ("" for
// none).
func onePerLine(parse func(lines []string) []string) namesByLine {
	return func(lines []string) [][]string {
		perLine := make([][]string, len(lines))
		for index, name := range parse(lines) {
			if name != "" {
				perLine[index] = []string{name}
			}
		}
		return perLine
	}
}

// isManifest reports whether the config lists the path as a manifest. A listed
// file whose base name has no parser is skipped: there is no way to read its
// requirements.
func isManifest(cfg config.Config, filePath string) bool {
	_, hasParser := manifestParsers[path.Base(filePath)]
	return hasParser && config.MatchAny(cfg.Manifests, filePath)
}

// addedRequirements lists requirements that appear in the new version of a
// manifest but not in the old one, so a version bump is not reported as a
// new dependency. diff must carry the whole file as context.
func addedRequirements(manifestPath, diff string) []addedRequirement {
	parse := manifestParsers[path.Base(manifestPath)]

	var oldLines, newLines []string
	var newIsAdded []bool
	inHunk := false
	for _, line := range strings.Split(diff, "\n") {
		if strings.HasPrefix(line, "@@") {
			inHunk = true
			continue
		}
		if !inHunk || line == "" {
			continue
		}
		switch line[0] {
		case ' ':
			oldLines = append(oldLines, line[1:])
			newLines = append(newLines, line[1:])
			newIsAdded = append(newIsAdded, false)
		case '-':
			oldLines = append(oldLines, line[1:])
		case '+':
			newLines = append(newLines, line[1:])
			newIsAdded = append(newIsAdded, true)
		}
	}

	existing := map[string]bool{}
	for _, names := range parse(oldLines) {
		for _, name := range names {
			existing[name] = true
		}
	}

	var added []addedRequirement
	for index, names := range parse(newLines) {
		if !newIsAdded[index] {
			continue
		}
		for _, name := range names {
			if existing[name] {
				continue
			}
			line := strings.TrimSpace(newLines[index])
			if len(names) > 1 {
				// The whole line would not say which entry is new.
				line = name
			}
			added = append(added, addedRequirement{name: name, line: line})
		}
	}
	return added
}

func goModNames(lines []string) []string {
	names := make([]string, len(lines))
	block := ""
	for index, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 0 || strings.HasPrefix(fields[0], "//") {
			continue
		}
		if block != "" {
			if fields[0] == ")" {
				block = ""
			} else if block == "require" && len(fields) >= 2 && strings.HasPrefix(fields[1], "v") {
				names[index] = fields[0]
			}
			continue
		}
		switch {
		case len(fields) >= 2 && fields[1] == "(":
			block = fields[0]
		case fields[0] == "require" && len(fields) >= 3:
			names[index] = fields[1]
		}
	}
	return names
}

var (
	jsonDependencySection = regexp.MustCompile(`^\s*"(?:dependencies|devDependencies|peerDependencies|optionalDependencies)"\s*:\s*\{`)
	jsonEntry             = regexp.MustCompile(`^\s*"([^"]+)"\s*:`)
)

func packageJSONNames(lines []string) []string {
	names := make([]string, len(lines))
	inSection := false
	for index, line := range lines {
		switch {
		case jsonDependencySection.MatchString(line):
			inSection = true
			// Single-line form: "dependencies": {}.
			if strings.Contains(line[strings.Index(line, "{"):], "}") {
				inSection = false
			}
		case inSection && strings.HasPrefix(strings.TrimSpace(line), "}"):
			inSection = false
		case inSection:
			if match := jsonEntry.FindStringSubmatch(line); match != nil {
				names[index] = match[1]
			}
		}
	}
	return names
}

var pythonName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*`)

// pythonRequirementName extracts the normalised project name from a PEP 508
// requirement such as "Requests[security]>=2".
func pythonRequirementName(requirement string) string {
	name := pythonName.FindString(strings.TrimSpace(requirement))
	return strings.ToLower(strings.ReplaceAll(name, "_", "-"))
}

func requirementsNames(lines []string) []string {
	names := make([]string, len(lines))
	for index, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "-") {
			continue
		}
		names[index] = pythonRequirementName(trimmed)
	}
	return names
}

var (
	tomlKey         = regexp.MustCompile(`^\s*("[^"]+"|[A-Za-z0-9_.-]+)\s*=`)
	tomlQuotedFirst = regexp.MustCompile(`^\s*"([^"]+)"`)
)

// tomlNames covers Cargo.toml and pyproject.toml: dependency tables
// ([dependencies], [tool.poetry.dependencies], [dependencies.serde]) and the
// PEP 621 arrays under [project] and [project.optional-dependencies].
func tomlNames(lines []string) [][]string {
	names := make([][]string, len(lines))
	section := ""
	inArray := false
	for index, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") && !inArray {
			section = strings.Trim(strings.SplitN(trimmed, "#", 2)[0], "[] \t")
			parts := strings.Split(section, ".")
			if len(parts) >= 2 && strings.HasSuffix(parts[len(parts)-2], "dependencies") {
				names[index] = []string{strings.Trim(parts[len(parts)-1], `"'`)}
			}
			continue
		}

		if inArray {
			if strings.HasPrefix(trimmed, "]") {
				inArray = false
			} else if match := tomlQuotedFirst.FindStringSubmatch(trimmed); match != nil {
				names[index] = []string{pythonRequirementName(match[1])}
			}
			continue
		}

		key := tomlKey.FindStringSubmatch(line)
		if key == nil {
			continue
		}
		parts := strings.Split(section, ".")
		lastSegment := parts[len(parts)-1]
		switch {
		case strings.HasSuffix(lastSegment, "dependencies") && section != "project.optional-dependencies":
			if key[1] != "python" {
				names[index] = []string{strings.Trim(key[1], `"`)}
			}
		case isPEP621Array(section, key[1]):
			if strings.HasSuffix(trimmed, "[") {
				inArray = true
			} else {
				names[index] = inlineArrayNames(trimmed)
			}
		}
	}
	return names
}

func isPEP621Array(section, key string) bool {
	return section == "project" && key == "dependencies" ||
		section == "project.optional-dependencies" || section == "dependency-groups"
}

var quotedString = regexp.MustCompile(`"([^"]+)"`)

// inlineArrayNames reads the requirements of a one-line array such as
// dependencies = ["click", "rich>=13"].
func inlineArrayNames(line string) []string {
	_, array, found := strings.Cut(line, "[")
	if !found {
		return nil
	}
	var names []string
	for _, match := range quotedString.FindAllStringSubmatch(array, -1) {
		names = append(names, pythonRequirementName(match[1]))
	}
	return names
}
