# Long-Running, Parallel & Debuggable CLI Progress Guidance

**Date:** 2026-12-09
**Size:** Small change
**Tracking:** `GOLDFISH-2-live-tail-human-progress-standard`

## Intent & Why

Long-running and parallel CLI commands (such as environment bring-up, builds, and E2E test suites) are frustrating when they go silent or dump interleaved walls of raw logs. Humans need clear signs of life, timing, and easy access to failure logs; agents need clean non-TTY/JSON output and debuggable artifacts. At the same time, Goldfish should not over-codify visual presentation or mandate a single terminal layout.

## Goals, Non-Goals & Anti-Goals

- **Goals:**
  - Clarify per-stream TTY detection in `SPEC.md` §3.2 (`stdout` for primary output, `stderr` for progress/diagnostics).
  - Add light, non-prescriptive guidance (`SHOULD`/`MAY`) in `SPEC.md` §3.5 for long-running and parallel commands (signs of life, timing, failure log pointers, clean non-TTY/`NO_COLOR`/JSON fallback).
  - Add a practical, example-backed section in `skills/goldfish/SKILL.md` covering human-and-agent ergonomics for long-running/parallel work (signs of life, elapsed timers & performance data, parallel progress without interleaved walls, `--verbose`/debug logs, failure log paths, optional color) using the `uv`/`yolo-jail` stacked live-tail + collapse pattern as a worked example.
- **Non-Goals:**
  - Shipping a Go `pkg/progress` library or adding new `goldfish check` probes.
  - Creating a separate `docs/patterns/` reference file.
- **Anti-Goals:**
  - Mandating color, spinners, or a specific multi-line TTY layout as normative `MUST` requirements.
  - Letting TTY progress bleed into `stdout` or `--json` output.

## Constraints

- Keep `SPEC.md` focused on operability and hygiene contracts (RFC 2119 keywords used accurately: `MUST` only for stream/hygiene invariants, `SHOULD`/`MAY` for UX craft).
- Keep `skills/goldfish/SKILL.md` concise and language-agnostic (Go, Python, Rust, Bash).
- Existing `just done` gate (`go test ./...`, `go vet`, `staticcheck`, `scripts/validate_examples.py`) remains green.

## Approaches Considered

1. **Lean `SPEC.md` update + practical section with worked example in `skills/goldfish/SKILL.md` (Selected)** — Fixes per-stream TTY wording in §3.2, adds a brief non-aesthetic §3.5, and puts principles + a concrete stacked live-tail text sketch in `SKILL.md`. *Trade-off:* language-agnostic, avoids over-specification, keeps agent guidance in one place.
2. **Approach 1 + standalone `docs/patterns/long-running-progress.md`** — Keeps `SKILL.md` shorter at the cost of maintaining another doc file.
3. **Approach 1 + zero-dep Go `pkg/progress` helper** — Eliminates duplicated ANSI redraw loops in Go repos, but adds a public API to maintain and nudges Goldfish toward prescribing one exact renderer.

## Planned Changes

1. **`SPEC.md` §3.2 (Stream Hygiene):** Update the color/TTY bullet so color defaults off when the *target output stream* (`stdout` for primary output, `stderr` for progress/diagnostics) is not a TTY, when `NO_COLOR` is set, or in JSON mode.
2. **`SPEC.md` §3.5 (Long-Running & Parallel Commands):** Add a short section with `SHOULD`/`MAY` guidance:
   - Emit progress and signs of life on `stderr` (never `stdout`).
   - Show elapsed timing and summarize completed/failed steps cleanly; on failure, point to persisted full logs or offer `--verbose` for deeper diagnostics.
   - Keep concurrent output readable rather than dumping interleaved raw logs; fall back to clean line-oriented plain output when `stderr` is not a TTY or `NO_COLOR` is set, and suppress animated redraws in JSON mode.
   - Explicitly note that visual styling (color, spinners, stacked live-tails) is discretionary, not a conformance `MUST`.
3. **`skills/goldfish/SKILL.md`:** Add a **"Long-Running, Parallel & Debuggable Commands"** section covering:
   - Core craft principles: signs of life, elapsed timers & performance/timing data, parallel clarity without interleaved log walls, persisted failure logs + `--verbose` debug logging, color as signal (never required), and structured data on request (`--json`).
   - A short concrete text sketch of the `uv`/`yolo-jail` stacked live-tail + collapse-on-completion pattern as a recommended example on a TTY, alongside its clean non-TTY fallback.

## Left to the Builder

- Exact prose wording and formatting in `SPEC.md` and `skills/goldfish/SKILL.md`.
- Verifying `just done` passes cleanly before committing.
