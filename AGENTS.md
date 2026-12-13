# Goldfish

Repo-specific architecture, commands, and constraints.

## Architecture

- **`SPEC.md`** — Normative Four-Pillar specification (L1–L3 conformance levels).
- **`schemas/decision-envelope.schema.json`** — JSON Schema (draft-07) for the operational Decision Envelope.
- **`schemas/cli-schema-v1.schema.json`** — JSON Schema (draft-07) for L2 `__schema` discovery (`CLI Schema v1`).
- **`schemas/data-provenance.schema.json`** — JSON Schema (draft-07) for cross-boundary `provenance`, `trust`, and `sensitivity` hints.
- **`schemas/doctor.schema.json`** — JSON Schema (draft-07) for Good Citizen `doctor --json` capability and storage `paths` reports.
- **`examples/`** — Worked Decision Envelope, CLI Schema v1, Data Provenance, and Doctor fixtures validated by `scripts/validate_examples.py`.
- **`cmd/goldfish/`** — Zero-dependency Go black-box conformance runner (`goldfish`) that dogfoods `SPEC.md` itself.
- **`internal/check/`** — Black-box probe engine for L1–L3 checks.
- **`pkg/decision/`** — Zero-dependency Go Decision Envelope validator, renderer, `PolicyTrace` attribution, and `ActionResult` streaming-vs-JSON helper.
- **`pkg/provenance/`** — Zero-dependency Go helper for `provenance`, `trust`, and `sensitivity` badges and validation.
- **`pkg/schema/`** — Zero-dependency Go CLI Schema v1 (`__schema`) builder and validator for stdlib Go CLIs.
- **`pkg/clitest/`** — Zero-dependency Go `testing.T` enforcement helpers (`AssertZeroSideEffects`, `AssertNoANSI`, `AssertHintsResolve`, `AssertConformance`).
- **`skills/goldfish/SKILL.md`** — Agent authoring skill covering bare-`PATH` self-teaching, composability, minimal briefings/skills, structured refusals, and `goldfish` gates.
- **`pack.toml`** + **`briefing/goldfish.md`** — YOLO pack delivering the skill, minimal briefing, and `goldfish` binary on `PATH`.
- **`llms.txt`** — Compact agent-facing entry point at repo root.
- **`roadmap.md`** — Priority order and settled architecture rulings (`OQ-1`–`OQ-3`).
- **`docs/reference/related-work.md`** — Pointers to external formal-methods, provenance, and CLI standards (Cedar/Lean 4, CaMeL, `statemap`, sibling specs).
- **`docs/reference/release-process.md`** — Exact-commit pre-tag release gate (`release-request.yml` -> `release.yml`), `tools/release-gate/`, and `CHANGELOG.md` contract.

## Commands

- `just check` — Format, lint (`go vet` + `staticcheck`), and run Go + Python example tests.
- `just check-ci` — Read-only verification gate used in CI (`gofmt -l`, `go vet`, `staticcheck`, `go test`, `scripts/validate_examples.py`).
- `just test` — Run `go test ./...` and `python3 scripts/validate_examples.py`.
- `just done` — Format and run `just check`.
- `go run ./cmd/goldfish check <bin> --level 1` — Run black-box conformance probes against a binary on `PATH`.

## Design Constraints

- **Zero runtime dependencies in Go.** Keep `go.mod` stdlib-only so `goldfish` and `pkg/` helpers can be imported anywhere without dependency bloat.
- **No CLI parser framework.** Do not introduce Cobra, Kong, or similar frameworks — enforcement packages must stay parser-agnostic.
- **Dogfood the spec.** `goldfish` itself must pass its own L1–L3 conformance checks (curated `--help`, zero side effects on read-only probes, honest `--output json`, no unrequested ANSI).
- **Schema and examples stay in lockstep.** Any change to `schemas/decision-envelope.schema.json` must update `examples/`, `pkg/decision/`, and `scripts/validate_examples.py` in the same commit.
