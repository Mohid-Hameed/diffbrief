package risk

import (
	"reflect"
	"strings"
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
		if got := isTestFile(defaults, filePath); got != want {
			t.Errorf("isTestFile(%q) = %v, want %v", filePath, got, want)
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
			got := CheckConfig(defaults, tc.files, nil)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("CheckConfig(defaults, ) = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestCheckNewDependency(t *testing.T) {
	cases := []struct {
		name     string
		manifest string
		diff     string
		want     []string
	}{
		{"go.mod require block", "go.mod", `@@ -1,6 +1,7 @@
 module x
 
 go 1.22
 
 require (
 	github.com/a/a v1.0.0
+	github.com/b/b v0.3.1 // indirect
 )
`, []string{"github.com/b/b v0.3.1 // indirect"}},
		{"go.mod single-line require", "go.mod", `@@ -1,3 +1,4 @@
 module x
 go 1.22
+require github.com/c/c v2.0.0
`, []string{"require github.com/c/c v2.0.0"}},
		{"go.mod version bump is not new", "go.mod", `@@ -3,4 +3,4 @@
 require (
-	github.com/a/a v1.0.0
+	github.com/a/a v1.1.0
 )
`, nil},
		{"go.mod replace block ignored", "go.mod", `@@ -3,4 +3,5 @@
 replace (
 	github.com/a/a v1.0.0 => ../a
+	github.com/b/b v1.0.0 => ../b
 )
`, nil},
		{"go.mod go directive ignored", "go.mod", `@@ -1,2 +1,2 @@
-go 1.21
+go 1.22
`, nil},
		{"package.json dependency", "web/package.json", `@@ -1,9 +1,10 @@
 {
   "name": "web",
   "version": "1.0.0",
   "dependencies": {
     "left-pad": "^1.0.0",
+    "react": "^18.0.0"
   },
   "scripts": {
+    "build": "tsc"
   }
 }
`, []string{`"react": "^18.0.0"`}},
		{"package.json devDependencies and version field", "package.json", `@@ -1,8 +1,8 @@
 {
-  "version": "1.0.0",
+  "version": "1.1.0",
   "devDependencies": {
+    "jest": "^29.0.0"
   }
 }
`, []string{`"jest": "^29.0.0"`}},
		{"package.json version bump", "package.json", `@@ -1,5 +1,5 @@
 {
   "dependencies": {
-    "react": "^17.0.0"
+    "react": "^18.0.0"
   }
 }
`, nil},
		{"requirements.txt", "requirements.txt", `@@ -1,2 +1,5 @@
 flask==2.0
+Requests[security]>=2.0
+# a comment
+-r other.txt
+
`, []string{"Requests[security]>=2.0"}},
		{"requirements.txt bump", "requirements.txt", `@@ -1,1 +1,1 @@
-flask==2.0
+flask==2.1
`, nil},
		{"Cargo.toml dependencies", "Cargo.toml", `@@ -1,8 +1,9 @@
 [package]
 name = "x"
 
 [dependencies]
 serde = "1"
+tokio = { version = "1", features = ["full"] }
`, []string{`tokio = { version = "1", features = ["full"] }`}},
		{"Cargo.toml package table is not a dependency", "Cargo.toml", `@@ -1,2 +1,3 @@
 [package]
 name = "x"
+version = "0.2.0"
`, nil},
		{"pyproject array", "pyproject.toml", `@@ -1,6 +1,7 @@
 [project]
 name = "x"
 dependencies = [
   "click>=8",
+  "rich>=13",
 ]
`, []string{`"rich>=13",`}},
		{"pyproject poetry table", "pyproject.toml", `@@ -1,5 +1,6 @@
 [tool.poetry.dependencies]
 python = "^3.11"
+httpx = "^0.27"
`, []string{`httpx = "^0.27"`}},
		{"non-manifest diff is not read", "main.go", "", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := []gitx.ChangedFile{{Path: tc.manifest, Status: "M"}}
			flags := CheckConfig(defaults, files, map[string]string{tc.manifest: tc.diff})
			var got []string
			for _, flag := range flags {
				if flag.Rule != RuleNewDep || flag.Path != tc.manifest {
					continue
				}
				got = append(got, strings.TrimPrefix(flag.Reason, "new requirement: "))
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("new requirements = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNewDependencySkipsDeletedManifest(t *testing.T) {
	files := []gitx.ChangedFile{{Path: "go.mod", Status: "D"}}
	diffs := map[string]string{"go.mod": "@@ -1,1 +0,0 @@\n-require a/b v1.0.0\n"}
	if got := CheckConfig(defaults, files, diffs); len(got) != 0 {
		t.Errorf("CheckConfig(defaults, ) = %+v, want no flags", got)
	}
}

func TestCheckCIAndSensitive(t *testing.T) {
	ci := func(filePath string) Flag { return Flag{RuleCIChanged, filePath, "CI configuration changed"} }
	sensitive := func(filePath string) Flag {
		return Flag{RuleSensitive, filePath, "file name suggests secrets or credentials"}
	}
	cases := []struct {
		name   string
		status string
		path   string
		want   []Flag
	}{
		{"workflow", "M", ".github/workflows/ci.yml", []Flag{ci(".github/workflows/ci.yml")}},
		{"deleted workflow", "D", ".github/workflows/ci.yml", []Flag{ci(".github/workflows/ci.yml")}},
		{"gitlab", "M", ".gitlab-ci.yml", []Flag{ci(".gitlab-ci.yml")}},
		{"circleci", "A", ".circleci/config.yml", []Flag{ci(".circleci/config.yml")}},
		{"jenkinsfile", "M", "Jenkinsfile", []Flag{ci("Jenkinsfile")}},
		{"github dir without workflows", "M", ".github/CODEOWNERS", nil},
		{".env", "A", ".env", []Flag{sensitive(".env")}},
		{".env.production", "A", "app/.env.production", []Flag{sensitive("app/.env.production")}},
		{"environment.md", "M", "docs/environment.md", nil},
		{"pem", "A", "certs/server.pem", []Flag{sensitive("certs/server.pem")}},
		{"key", "M", "server.key", []Flag{sensitive("server.key")}},
		{"id_rsa", "A", "home/.ssh/id_rsa", []Flag{sensitive("home/.ssh/id_rsa")}},
		{"id_rsa.pub", "A", "id_rsa.pub", []Flag{sensitive("id_rsa.pub")}},
		{"secret in path", "M", "config/Secrets.yaml", []Flag{sensitive("config/Secrets.yaml")}},
		{"credentials in path", "M", "aws/credentials", []Flag{sensitive("aws/credentials")}},
		{"deleted secret", "D", "secrets.yaml", nil},
		{"monkey.txt", "M", "monkey.txt", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CheckConfig(defaults, []gitx.ChangedFile{{Path: tc.path, Status: tc.status}}, nil)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("CheckConfig(defaults, ) = %+v, want %+v", got, tc.want)
			}
		})
	}
}
