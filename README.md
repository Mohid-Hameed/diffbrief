# diffbrief

Turn a git range into a short review brief: grouped changes and risk flags, fully offline.

## The problem

Branches written by coding agents often touch dozens of files in one go. A reviewer gets a flat diff with no sense of which files belong together or which changes need a closer look: source edited without tests, tests deleted, new dependencies, CI or secret-like files touched.

Hosted review bots can summarize a change, but they need an account and send code off the machine. `git diff` and `git log` have the data but no grouping and no flags.

diffbrief reads a local git range and prints a brief. It groups related files using directory layout and past co-change history, and flags risky changes with simple rules that each state their reason. It makes no network calls and no model calls.

## How it works

diffbrief is a single Go binary with no third-party dependencies. It shells out to the local `git` CLI.

```mermaid
flowchart LR
  A[diffbrief CLI flags] --> B[config: .diffbrief.json]
  A --> C[gitx: git diff / git log]
  C --> D[changed files]
  C --> E[prior commits]
  D --> F[risk rules]
  B --> F
  D --> G[cluster: dir + co-change]
  E --> G
  F --> H[Brief]
  G --> H
  H --> I{hook set?}
  I -- yes --> J[local command via stdin JSON]
  J --> H2[Brief + hook output]
  I -- no --> H2
  H2 --> K[report: text / markdown / json]
```

**Data flow**

1. `internal/gitx` runs `git diff --numstat`, `git diff --name-status` and `git log --name-only` for a `base..head` range in a repo directory. It parses the output into `ChangedFile{Path, Status, Added, Deleted}` and `Commit{Hash, Subject, Files}`.
2. `internal/config` loads `.diffbrief.json` from the repo root and fills in defaults. Files matching `ignore` are dropped before clustering and flagging, and the totals line reports how many were ignored.
3. `internal/risk` takes the changed files and the config and returns a list of `Flag{Rule, Path, Reason}`. The rules are:
   - `test-missing`
   - `test-deleted`
   - `new-dependency`: added lines in `go.mod`, `package.json`, `requirements.txt`, `pyproject.toml` or `Cargo.toml`
   - `ci-changed`
   - `sensitive-file`
4. `internal/cluster` builds a graph over the changed files. Two files get an edge if they share a parent directory, or if their co-change Jaccard score over the last N commits before `base` is at least a threshold. Connected components (union-find) become clusters. Each cluster is labelled by its common path prefix, and clusters are ordered by lines changed.
5. `internal/hook`, if `--hook` is set, runs a local command, writes the brief as JSON to its stdin, and captures stdout with a timeout.
6. `internal/report` renders the `Brief{Range, Files, Clusters, Flags, HookOutput}` as text (default), Markdown, or JSON.

`internal/cli` exposes `Run(args, stdout, stderr) int`, so `main`, the tests and the demo program share one code path.

For tests and demos, `internal/histfix` reads plain-text `.history` files (sections for commits, file contents, deletions and tags) and builds a real git repo in a temp directory with a fixed author and date.

**Trade-offs**

- Clusters are connected components, so a chain of links (A with B, B with C) puts A, B and C in one cluster even if A and C are unrelated.
- Co-change links only exist where history exists. With zero history commits, only the shared-directory edge remains.
- The risk rules look at paths, file names and manifest lines. `test-missing`, for example, checks whether a test file under the same directory changed. It does not read code and cannot tell whether a test covers the change.
- `new-dependency` understands only the five manifest formats listed above.
- A hook command line is split on whitespace and started without a shell, so quotes and pipes are not interpreted. Hook output is capped at 64 KB.
- It needs the `git` CLI on `PATH` and reads a local repo, so it runs before a PR exists but gives nothing hosted, such as comments on a PR.

## What's different

| | diffbrief | git diff / git log | CodeRabbit / Copilot PR review | reviewdog | difftastic |
| --- | --- | --- | --- | --- | --- |
| Groups changed files | Yes: shared directory plus co-change history | No | Not covered here | No | No, works per file |
| Risk flags | Yes: five rules, each names rule, file and reason | No | Not covered here | Relays linter output, has no rules of its own | No |
| Runs locally with no network | Yes | Yes | No, hosted | Needs CI wiring | Yes |
| Needs an account | No | No | Yes | No | No |
| Works on a branch before a PR exists | Yes | Yes | No, runs on the PR | Runs in CI | Yes |
| Per-file syntax-aware diff | No | No | Not covered here | No | Yes |

diffbrief builds on the same git output as `git diff` and `git log`. It works at the level of file groups and flags, so it can be used next to difftastic.

## Quickstart

### Install

diffbrief needs `git` and a Go toolchain matching the version in `go.mod`.

macOS:

```sh
brew install git go
```

Linux: install `git` and `go` with your distribution's package manager, or use the official Go tarball.

Then, from a clone of this repository:

```sh
go mod download
go build -o diffbrief ./cmd/diffbrief
```

### Usage

```sh
diffbrief --base main [--head HEAD] [--format text|md|json] [--out FILE]
```

- `--format` selects the report: `text` (default), `md` for pasting into a PR description, or `json` (schema `version: 1`).
- `--out FILE` writes the report to a file instead of stdout.
- `--config PATH` uses a specific config file instead of `.diffbrief.json` in the repo root.
- `--fail-on-risk` exits with code 1 when any risk flag is raised.
- `--hook "CMD ARGS"` and `--hook-timeout` run a local hook (see below).

The examples below use `examples/demo`, which builds a temporary git repo from a `.history` file and runs the CLI against it.

Text report:

```
$ go run ./examples/demo -history examples/agent-branch.history -- --base base
Range: base..HEAD
6 files changed (+20 -10)

Cluster 1: internal (+14 -3)
  M  internal/api/handler.go  +13 -2
  M  internal/web/routes.go  +1 -1
  linked: internal/api/handler.go <-> internal/web/routes.go (co-changed in 5 of 5 commits)

Cluster 2: internal/store (+0 -5)
  D  internal/store/store_test.go  +0 -5

Cluster 3: .github/workflows (+2 -2)
  M  .github/workflows/ci.yml  +2 -2

Cluster 4: (root) (+2 -0)
  M  go.mod  +2 -0

Cluster 5: docs (+2 -0)
  M  docs/usage.md  +2 -0

Risk flags
RISK ci-changed .github/workflows/ci.yml: CI configuration changed
RISK new-dependency go.mod: new requirement: require github.com/hashicorp/golang-lru/v2 v2.0.7
RISK test-deleted internal/store/store_test.go: test file deleted
RISK test-missing internal/api/handler.go: changed without a test change in internal/api
RISK test-missing internal/web/routes.go: changed without a test change in internal/web
```

Markdown report:

```
$ go run ./examples/demo -history examples/agent-branch.history -- --base base --format md
# Review brief: base..HEAD

6 files changed (+20 -10)

## Clusters

### internal

| Status | File | + | - |
| --- | --- | ---: | ---: |
| M | internal/api/handler.go | 13 | 2 |
| M | internal/web/routes.go | 1 | 1 |

Linked: `internal/api/handler.go` <-> `internal/web/routes.go` (co-changed in 5 of 5 commits)

### internal/store

| Status | File | + | - |
| --- | --- | ---: | ---: |
| D | internal/store/store_test.go | 0 | 5 |

### .github/workflows

| Status | File | + | - |
| --- | --- | ---: | ---: |
| M | .github/workflows/ci.yml | 2 | 2 |

### (root)

| Status | File | + | - |
| --- | --- | ---: | ---: |
| M | go.mod | 2 | 0 |

### docs

| Status | File | + | - |
| --- | --- | ---: | ---: |
| M | docs/usage.md | 2 | 0 |

## Risk flags

- `ci-changed` .github/workflows/ci.yml: CI configuration changed
- `new-dependency` go.mod: new requirement: require github.com/hashicorp/golang-lru/v2 v2.0.7
- `test-deleted` internal/store/store_test.go: test file deleted
- `test-missing` internal/api/handler.go: changed without a test change in internal/api
- `test-missing` internal/web/routes.go: changed without a test change in internal/web
```

### Configuration

diffbrief reads `.diffbrief.json` from the repository root, or the file given with `--config PATH`. Every key is optional; see `.diffbrief.example.json`. Unknown keys and invalid values fail the run with a message naming them.

- `ignore`: globs for files to leave out of clusters and flags. The totals line shows `(N ignored)`.
- `test_patterns`, `ci`: globs that mark test files and CI files.
- `source_extensions`: extensions, each starting with a dot (`".go"`), that `test-missing` treats as source.
- `manifests`: globs for dependency files. The file name must be one of `go.mod`, `package.json`, `requirements.txt`, `pyproject.toml`, `Cargo.toml`, because those are the formats diffbrief can read. Other names, such as `requirements-dev.txt`, are rejected.
- `sensitive`: globs for secret-like files. Matching is case-insensitive: the pattern and the path are both lower-cased first, so a character class such as `[A-Z]` becomes `[a-z]`.
- `disable_rules`: rule names to turn off: `test-missing`, `test-deleted`, `new-dependency`, `ci-changed`, `sensitive-file`. Other names are rejected.
- `cochange_threshold`: Jaccard score, above 0 and up to 1, at which two files in different directories are linked.

Globs support `*`, `?`, character classes and `**` for any number of directories.

Example run against a history whose config ignores docs and disables the CI rule:

```
$ go run ./examples/demo -history examples/configured.history -- --base base
Range: base..HEAD
2 files changed (+2 -2) (1 ignored)

Cluster 1: .github/workflows (+1 -1)
  M  .github/workflows/ci.yml  +1 -1

Cluster 2: internal/api (+1 -1)
  M  internal/api/handler.go  +1 -1

Risk flags
RISK test-missing internal/api/handler.go: changed without a test change in internal/api
```

### Hooks

`--hook "CMD ARGS"` runs a local command after the brief is built, for example a script that asks a local model to comment on it. The core never needs one.

- **Input:** the command runs in the repository directory and receives the brief on stdin as the same JSON that `--format json` prints (schema `version: 1`: `range`, `totals`, `clusters`, `flags`). `hook_output` is empty in the input.
- **Output:** stdout, up to 64 KB, appears under "Notes from hook" in `text` and `md` output and in the `hook_output` field of `json` output.
- **Failure:** if the command cannot start, exits non-zero or runs past the timeout (default `30s`, set with `--hook-timeout`), diffbrief prints a warning with the command's stderr to stderr and renders the brief without notes. The exit code is not changed by a hook failure.

`examples/hooks/countfiles/main.go` is a complete hook of about 30 lines:

```
$ go run ./examples/demo -history examples/agent-branch.history -- --base base --hook "go run ./examples/hooks/countfiles"
Range: base..HEAD
6 files changed (+20 -10)

Cluster 1: internal (+14 -3)
  M  internal/api/handler.go  +13 -2
  M  internal/web/routes.go  +1 -1
  linked: internal/api/handler.go <-> internal/web/routes.go (co-changed in 5 of 5 commits)

Cluster 2: internal/store (+0 -5)
  D  internal/store/store_test.go  +0 -5

Cluster 3: .github/workflows (+2 -2)
  M  .github/workflows/ci.yml  +2 -2

Cluster 4: (root) (+2 -0)
  M  go.mod  +2 -0

Cluster 5: docs (+2 -0)
  M  docs/usage.md  +2 -0

Risk flags
RISK ci-changed .github/workflows/ci.yml: CI configuration changed
RISK new-dependency go.mod: new requirement: require github.com/hashicorp/golang-lru/v2 v2.0.7
RISK test-deleted internal/store/store_test.go: test file deleted
RISK test-missing internal/api/handler.go: changed without a test change in internal/api
RISK test-missing internal/web/routes.go: changed without a test change in internal/web

Notes from hook
hook: 6 files in 5 clusters
```

Because the hook runs in the repository being reviewed, a relative path like the one above only works when that repository contains the hook. Otherwise build the hook once (`go build -o /usr/local/bin/countfiles ./examples/hooks/countfiles`) and pass its absolute path.

### Not yet implemented

Nothing from the original plan.

## Project structure and tests

```
cmd/diffbrief/        main entry point
internal/cli/         flag parsing and Run(args, stdout, stderr) int
internal/gitx/        runs git, parses diff and log output
internal/risk/        risk rules
internal/cluster/     directory and co-change clustering
internal/config/      .diffbrief.json loading and glob matching
internal/hook/        optional local hook runner
internal/report/      text, Markdown and JSON renderers
internal/histfix/     builds temp git repos from .history files
examples/             demo program, .history fixtures, countfiles hook
.diffbrief.example.json
```

Run the tests:

```sh
go test ./...
```

## About

This project was planned and built by an autonomous multi-agent pipeline (AutonomousLab) under the owner's account.
