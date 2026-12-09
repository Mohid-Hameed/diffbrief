# diffbrief

Turn a git range into a short review brief: grouped changes and risk flags, fully offline.

Branches written by coding agents often touch dozens of files at once, and a flat diff gives a reviewer no sense of which files belong together. It also hides the changes that need a closer look, such as source edited without tests or new dependencies.

## Usage

```
diffbrief --base main [--head HEAD] [--format text|md|json] [--out FILE]
```

`--format` selects the report: `text` (default), `md` for pasting into a PR description, or `json` (schema `version: 1`). `--out FILE` writes the report to a file instead of stdout.

Sample `--format md` output:

```markdown
# Review brief: base..HEAD

3 files changed (+35 -5)

## Clusters

### api

| Status | File | + | - |
| --- | --- | ---: | ---: |
| M | api/handler.go | 30 | 4 |
| R | api/router.go -> api/routes.go | 5 | 1 |

Linked: `api/handler.go` <-> `api/routes.go` (co-changed in 3 of 4 commits)

### assets

| Status | File | + | - |
| --- | --- | ---: | ---: |
| A | assets/logo.png | - | - |

## Risk flags

- `test-missing` api/handler.go: source changed without a test
- `sensitive-file` .env: looks like a secrets file
```

## Configuration

diffbrief reads `.diffbrief.json` from the repository root, or the file given with `--config PATH`. Every key is optional; see `.diffbrief.example.json`. Unknown keys and invalid values fail the run with a message naming them.

- `ignore`: globs for files to leave out of clusters and flags. The totals line shows `(N ignored)`.
- `test_patterns`, `ci`: globs that mark test files and CI files.
- `source_extensions`: extensions, each starting with a dot (`".go"`), that `test-missing` treats as source.
- `manifests`: globs for dependency files. The file name must be one of `go.mod`, `package.json`, `requirements.txt`, `pyproject.toml`, `Cargo.toml`, because those are the formats diffbrief can read. Other names, such as `requirements-dev.txt`, are rejected.
- `sensitive`: globs for secret-like files. These match case-insensitively: both the pattern and the path are lower-cased first, so a character class such as `[A-Z]` is lower-cased too (`[a-z]`).
- `disable_rules`: rule names to turn off: `test-missing`, `test-deleted`, `new-dependency`, `ci-changed`, `sensitive-file`. Other names are rejected.
- `cochange_threshold`: Jaccard score from above 0 up to 1 at which two files in different directories are linked.

Globs support `*`, `?`, character classes and `**` for any number of directories.

## Writing hooks

`--hook "CMD ARGS"` runs a local command after the brief is built, for example a script that asks a local model to comment on it. The command line is split on whitespace and started directly, without a shell, so quotes and pipes are not interpreted. `--hook-timeout` sets the time limit (default `30s`).

- **Input:** the command runs in the repository directory and receives the brief on stdin as the same JSON that `--format json` prints (schema `version: 1`: `range`, `totals`, `clusters`, `flags`). `hook_output` is empty in the input.
- **Output:** whatever the command writes to stdout, up to 64 KB (the rest is dropped), appears under "Notes from hook" in `text` and `md` output and in the `hook_output` field of `json` output.
- **Failure:** if the command cannot start, exits non-zero or runs past the timeout, diffbrief prints a warning with the command's stderr to stderr and renders the brief without notes. The exit code is not changed by a hook failure.

`examples/hooks/countfiles/main.go` is a complete hook in about 30 lines. It prints `hook: N files in M clusters`:

```
diffbrief --base main --hook "go run ./examples/hooks/countfiles"
```

Because the hook runs in the repository being reviewed, a relative path like the one above only works when that repository contains the hook. Otherwise build the hook once (`go build -o /usr/local/bin/countfiles ./examples/hooks/countfiles`) and pass its absolute path.
