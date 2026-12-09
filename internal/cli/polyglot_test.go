package cli

import (
	"strings"
	"testing"
)

const polyglotHistory = `-- commit: initial --
-- file: go.mod --
module example.com/app

go 1.22

require github.com/old/dep v1.0.0
-- file: package.json --
{
  "name": "web",
  "dependencies": {
    "left-pad": "1.0.0"
  }
}
-- file: requirements.txt --
flask==2.0
-- file: Cargo.toml --
[package]
name = "x"

[dependencies]
serde = "1.0"
-- file: svc/app.py --
x = 1
-- file: svc/test_app.py --
def test_x(): pass
-- file: web/index.ts --
export const a = 1
-- file: lib/util.go --
package lib
-- file: lib/util_test.go --
package lib
-- file: pkg/mod.rs --
fn main() {}
-- tag: base --
-- commit: agent work --
-- file: go.mod --
module example.com/app

go 1.22

require github.com/old/dep v1.1.0
-- file: package.json --
{
  "name": "web",
  "dependencies": {
    "left-pad": "1.0.1",
    "lodash": "^4.17.21"
  }
}
-- file: requirements.txt --
flask==2.1
requests>=2.31
-- file: Cargo.toml --
[package]
name = "x"

[dependencies]
serde = "1.0"
tokio = "1"
-- file: svc/app.py --
x = 2
-- file: svc/test_app.py --
def test_x(): assert True
-- file: web/index.ts --
export const a = 2
-- file: lib/util.go --
package lib

func F() {}
-- file: pkg/mod.rs --
fn main() { println!() }
-- file: .env --
TOKEN=abc
-- file: config/server.pem --
KEY
-- file: .gitlab-ci.yml --
stages: [test]
-- file: Jenkinsfile --
pipeline {}
-- file: docs/secrets-notes.md --
hi
`

func TestPolyglotBranchFlagsExpectedPaths(t *testing.T) {
	repo := buildRepo(t, polyglotHistory)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--fail-on-risk")
	if code != 1 {
		t.Fatalf("exit %d, stderr %s\n%s", code, stderr, out)
	}
	_, section, found := strings.Cut(out, "\nRisk flags\n")
	if !found {
		t.Fatalf("no section:\n%s", out)
	}
	var got []string
	for _, line := range strings.Split(strings.TrimSpace(section), "\n") {
		if !strings.HasPrefix(line, "RISK ") {
			t.Fatalf("bad line %q", line)
		}
		fields := strings.Fields(line)
		got = append(got, fields[1]+" "+strings.TrimSuffix(fields[2], ":"))
	}
	want := []string{
		"ci-changed .gitlab-ci.yml",
		"ci-changed Jenkinsfile",
		"new-dependency Cargo.toml",
		"new-dependency package.json",
		"new-dependency requirements.txt",
		"sensitive-file .env",
		"sensitive-file config/server.pem",
		"sensitive-file docs/secrets-notes.md",
		"test-missing lib/util.go",
		"test-missing pkg/mod.rs",
		"test-missing web/index.ts",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("flags =\n%s\nwant\n%s\nfull output:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"), out)
	}
}

func TestNewDependencyReasonShowsOnlyAddedRequirement(t *testing.T) {
	repo := buildRepo(t, polyglotHistory)
	out, _, _ := runCLI(t, "--repo", repo, "--base", "base")
	seen := 0
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(line, "RISK new-dependency package.json"):
			seen++
			if !strings.Contains(line, "lodash") || strings.Contains(line, "left-pad") {
				t.Errorf("package.json reason: %q", line)
			}
		case strings.HasPrefix(line, "RISK new-dependency requirements.txt"):
			seen++
			if !strings.Contains(line, "requests") || strings.Contains(line, "flask") {
				t.Errorf("requirements reason: %q", line)
			}
		case strings.HasPrefix(line, "RISK new-dependency Cargo.toml"):
			seen++
			if !strings.Contains(line, "tokio") {
				t.Errorf("cargo reason: %q", line)
			}
		}
	}
	if seen != 3 {
		t.Errorf("saw %d dependency lines in:\n%s", seen, out)
	}
}

func TestVersionBumpAndTestedChangesAreNotFlagged(t *testing.T) {
	repo := buildRepo(t, polyglotHistory)
	out, _, _ := runCLI(t, "--repo", repo, "--base", "base")
	for _, unwanted := range []string{
		"RISK new-dependency go.mod",
		"RISK test-missing svc/app.py",
		"test-deleted",
	} {
		if strings.Contains(out, unwanted) {
			t.Errorf("unexpected %q in:\n%s", unwanted, out)
		}
	}
}

func TestSiblingTestsDirectoryCoversSource(t *testing.T) {
	repo := buildRepo(t, `-- commit: one --
-- file: src/a.py --
x = 1
-- file: tests/test_a.py --
def test_a(): pass
-- tag: base --
-- commit: two --
-- file: src/a.py --
x = 2
-- file: tests/test_a.py --
def test_a(): assert 1
`)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--fail-on-risk")
	if code != 0 {
		t.Fatalf("exit %d: %s\n%s", code, stderr, out)
	}
}

func TestDeletedSourceIsNotFlaggedMissingTest(t *testing.T) {
	repo := buildRepo(t, `-- commit: one --
-- file: a/old.go --
package a
-- file: b/x_test.go --
package b
-- tag: base --
-- commit: two --
-- delete: a/old.go --
-- delete: b/x_test.go --
`)
	out, _, _ := runCLI(t, "--repo", repo, "--base", "base")
	if strings.Contains(out, "test-missing a/old.go") {
		t.Errorf("deleted source flagged:\n%s", out)
	}
	if !strings.Contains(out, "RISK test-deleted b/x_test.go") {
		t.Errorf("test-deleted missing:\n%s", out)
	}
}

const renamedManifestHistory = `-- commit: initial --
-- file: requirements.txt --
flask==2.0
requests>=2.31
click==8.1
-- tag: base --
-- commit: move manifest --
-- delete: requirements.txt --
-- file: app/requirements.txt --
flask==2.0
requests>=2.31
click==8.1
`

func TestRenamedManifestWithoutEditsIsNotNewDependency(t *testing.T) {
	repo := buildRepo(t, renamedManifestHistory)
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base", "--fail-on-risk")
	if code != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, stderr)
	}
	if strings.Contains(out, "new-dependency") {
		t.Errorf("pure rename flagged a dependency:\n%s", out)
	}
}

func TestRenamedManifestFlagsOnlyTheAddedRequirement(t *testing.T) {
	repo := buildRepo(t, renamedManifestHistory+"rich==13.0\n")
	out, stderr, code := runCLI(t, "--repo", repo, "--base", "base")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if !strings.Contains(out, "RISK new-dependency app/requirements.txt") || !strings.Contains(out, "rich==13.0") {
		t.Errorf("added requirement not flagged:\n%s", out)
	}
	for _, line := range strings.Split(out, "\n") {
		if !strings.HasPrefix(line, "RISK new-dependency") {
			continue
		}
		for _, existing := range []string{"flask", "requests", "click"} {
			if strings.Contains(line, existing) {
				t.Errorf("existing requirement %s flagged: %s", existing, line)
			}
		}
	}
}
