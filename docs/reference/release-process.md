# Release Process

Goldfish uses an exact-commit pre-tag release gate driven by [CHANGELOG.md](../../CHANGELOG.md). Release notes are written and checked before any tag exists, CI verifies the exact commit SHA before tagging, and publication only runs after that proof passes.

## 1. Prepare `CHANGELOG.md`

Add a dated Keep a Changelog section at the top of `CHANGELOG.md` (below `## [Unreleased]`):

```markdown
## [0.2.0] - 2026-12-15

Lead summary paragraph in plain, active English.

### Added

- **Topic:** What changed for callers and why it matters.
```

Notes must follow `prose-style`: American English, active voice, no em-dashes, no marketing filler, and no commit-subject bullet dumps. Validate locally before pushing:

```bash
sh scripts/release-version.sh
sh scripts/changelog-section.sh "$(sh scripts/release-version.sh)"
just check-ci
```

## 2. Trigger a Release (`just release`)

Run `just release` from a clean `main` checkout that matches `origin/main`:

```bash
just release
```

`just release` accepts no positional version argument. It reads the newest dated heading from `CHANGELOG.md`, validates the section, verifies `HEAD == origin/main`, and dispatches `.github/workflows/release-request.yml` with the frozen 40-character `HEAD` SHA.

## 3. Two-Phase CI Boundary

1. **`release-request.yml` (`eligibility` + `prepare-target`):** Runs with read-only repository permissions (no publication tokens). It validates the frozen SHA on `origin/main`, extracts `CHANGELOG.md`, checks `tools/release-gate` against `.github/workflows/ci.yml` (dispatching `ci.yml` with `inputs.sha` under non-cancelling concurrency group `CI-release-<sha>` if missing or cancelled, never retrying a failed run), and dry-runs `go build ./cmd/goldfish`.
2. **`release-request.yml` (`tag-and-release`):** Refuses workflow reruns (`GITHUB_RUN_ATTEMPT != 1`), re-verifies the exact-SHA CI proof, creates annotated tag `vX.Y.Z` at the frozen SHA, pushes it, and dispatches `.github/workflows/release.yml`.
3. **`release.yml`:** Verifies that `vX.Y.Z` resolves to the frozen SHA, extracts release notes with `scripts/changelog-section.sh --link-base`, and runs GoReleaser.

## 4. Inspection & Recovery

Check the latest tag or inspect release workflow runs without mutating anything:

```bash
just last-release
gh run list -R mschulkind-oss/goldfish --workflow release-request.yml --limit 5
gh run list -R mschulkind-oss/goldfish --workflow release.yml --limit 5
```

If `tag-and-release` fails before dispatching `release.yml` after the tag was already pushed to the exact `HEAD` commit, re-running `just release` resumes cleanly when `vX.Y.Z` already points to `HEAD`.
