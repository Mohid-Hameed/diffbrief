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
