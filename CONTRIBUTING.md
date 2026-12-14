# Contributing to Claude Cleaner

Thank you for your interest in contributing!

## Tech stack

| Layer | Tool |
| --- | --- |
| CLI / TUI | Go 1.25+, [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Lip Gloss](https://github.com/charmbracelet/lipgloss) |
| npm wrapper | Node.js 20+ (launcher selects bundled native binary) |
| Releases | [GoReleaser](https://goreleaser.com) + GitHub Actions |
| Demo GIFs | [VHS](https://github.com/charmbracelet/vhs) |

## Prerequisites

- [Go 1.25+](https://go.dev/dl/)
- [Node.js 20+](https://nodejs.org/) (for npm wrapper scripts)
- Git

## Set up

```bash
git clone https://github.com/ePlus-DEV/claude-cleaner.git
cd claude-cleaner
go mod tidy
```

## Build & run

```bash
go build -o claude-cleaner .
./claude-cleaner --help
```

Or without building:

```bash
go run . --help
go run . --claude-dir /path/to/.claude
```

### Test the update flow

```bash
go run . --mock-update
```

Injects a fake `v99.0.0` — triggers the update prompt on startup without publishing a real release. Press `n` to skip into the list; header shows `⬆ v99.0.0 available  press u to update`.

## Run with fake data (no real Claude install needed)

Use the included seed script to create fake session data:

```bash
# macOS / Linux
node demo/seed.js /tmp/claude-demo
go run . --claude-dir /tmp/claude-demo
```

```powershell
# Windows
node demo/seed.js $env:TEMP\claude-demo
go run . --claude-dir $env:TEMP\claude-demo
```

Creates 5 fake project sessions of various sizes — enough to test all TUI flows (navigate, select, delete, cancel) without touching real Claude data.

## Tests

```bash
go test -v ./...
go test -v -run TestFormatTokens ./...   # run a specific test
```

The test suite covers: TUI state transitions, all key bindings, progress bar messages, CLI detection messages, update check messages, scanner helpers (token fields, dedup, path encoding), deletion safety (`safeRemove`), and edge cases (empty list, malformed JSON, nonexistent paths).

### Test helpers

`model_test.go` exports two session factories:

| Helper | Use |
| --- | --- |
| `fakeSessions(n)` | n minimal sessions — fast, for state/key tests |
| `realisticSessions()` | 7 sessions with varied tokens, sizes, HasData flags — mirrors real data shape |

## Project structure

```
main.go           — entry point, flag parsing, resolveClaudeDir, --mock-update
scanner.go        — Session type, scanning from ~/.claude.json, safeRemove,
                    smartDelete, RunDelete, DetectClaudeCLI, formatTokens, helpers
updater.go        — CheckLatestVersion (npm registry), semver comparison
model.go          — Bubble Tea TUI model
                    states: loading → updatePrompt → list → confirm → deleting → done
                    key handlers, viewList, viewDeleting (progress bar), viewDone,
                    renderHeader (claude CLI status, version + update badge, scanned time)
scanner_test.go   — unit tests for scanning, tokens, dedup, deletion helpers
model_test.go     — unit tests for all TUI states, key bindings, message handling
updater_test.go   — unit tests for semver comparison, update message handling

scripts/
  build-npm-binaries.js — builds and bundles native executables for supported targets
  targets.js      — maps Node platform/architecture to Go build targets
  run.js          — npm launcher: selects and executes the bundled binary
  verify-npm-pack.js — validates packed binaries and absence of install hooks
  legacy-launcher.sh — preserves the older Unix self-update path
  sync-version.js — syncs package.json version → main.go

demo/
  seed.js         — creates fake ~/.claude/projects data for VHS recordings
  *.tape          — VHS scripts for demo GIFs

.github/workflows/
  ci.yml          — Go tests (1.25 / 1.26 × Windows / macOS / Linux) on push / PR
  release.yml     — GoReleaser (archives) + bundled native npm package
  demo.yml        — verify binary/package version and regenerate demo GIFs on change
  snyk.yml        — dependency vulnerability scan (push / PR + weekly)
```

### Key data flow

```
~/.claude.json  ──→  scanSessions()  ──→  []Session  ──→  model.sessions
                      └─ token fields: lastTotalInputTokens etc.
                      └─ deduplicateProjects (Windows path case-insensitive)
                      └─ encodePath → ~/.claude/projects/<hash>/ for HasData/size/mtime

Deletion chain (smartDelete):
  1. exec.LookPath("claude") → claude project purge -y <path>
  2. os.Stat(s.Path) — if still exists → safeRemove (os.RemoveAll, path-validated)

All-selected optimisation:
  RunDelete detects len(selected)==len(sessions) → claude project purge --all -y
  → verify each folder → safeRemove remaining
```

### Test the bundled npm package

```bash
npm run build:npm-binaries -- --current
npm pack --dry-run --ignore-scripts --json | node scripts/verify-npm-pack.js --current
node scripts/run.js --version
```

The release workflow builds all six targets using `npm run build:npm-binaries`. CI also installs a locally packed tarball with lifecycle scripts disabled.

## Releasing a new version

Version is sourced from `package.json`. Running `npm version` syncs it to `main.go` automatically.

```bash
# Patch release (1.0.0 → 1.0.1)
npm version patch

# Minor release (1.0.0 → 1.1.0)
npm version minor

# Major release (1.0.0 → 2.0.0)
npm version major
```

Open a release PR containing the version bump and changelog update, then merge it into `main`.

Publishing is intentionally manual at the GitHub Release boundary:

1. Create a GitHub Release for `v<version>` from the merged `main` commit.
2. Click **Publish release**.
3. The Release workflow starts from the `release.published` event.
4. It verifies the tag matches both `package.json` and `main.go`.
5. GoReleaser builds the cross-platform archives and checksums locally, then the workflow uploads them to that published GitHub Release.
6. The release workflow builds all six npm executables and verifies package contents before publishing. No postinstall downloads are needed.

Merging code or bumping `package.json` does not publish anything by itself.

The workflow can also be rerun manually. Leave the tag input blank to automatically use the latest published GitHub Release, or provide an older published tag explicitly. Existing npm versions are detected and skipped. After a new publish, the workflow waits for npm registry propagation; if a rerun hits a version that is still staged/processing, it waits instead of attempting to overwrite the same version.

npm publishing uses npm Trusted Publishing (OIDC) from the `release.yml` GitHub Actions workflow. No long-lived `NPM_TOKEN` secret is required.

## Submitting changes

1. Fork the repository.
2. Create a feature branch: `git checkout -b feat/my-feature`
3. Make your changes and add tests where applicable.
4. Ensure `go test ./...` passes.
5. Open a pull request against `main`.

### Commit style

Follow [Conventional Commits](https://www.conventionalcommits.org/):

```
feat: add session filtering by size
fix: prevent deletion outside projects directory
chore: update dependencies
docs: improve README install section
```

## Reporting issues

Open an issue at [github.com/ePlus-DEV/claude-cleaner/issues](https://github.com/ePlus-DEV/claude-cleaner/issues).

Include:
- OS and architecture
- `claude-cleaner --version` output
- Steps to reproduce
- Expected vs actual behavior

## License

By contributing, you agree that your contributions will be licensed under the [MIT License](LICENSE).
