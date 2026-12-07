---
title: "Distribution, Enforcement, and Webpage — Implementation Plan Seed"
status: draft
stage: DESIGN
next: "Complete this seed into a full implementation plan after OQ-1, OQ-2, and OQ-3 are ruled."
depends-on:
  - distribution-and-enforcement.md#OQ-1
  - distribution-and-enforcement.md#OQ-2
  - distribution-and-enforcement.md#OQ-3
---

# Distribution, Enforcement, and Webpage — Implementation Plan Seed

**Status:** 2026-12-06 — seeded during design; not a hand-off, and incomplete until [`distribution-and-enforcement.md`](distribution-and-enforcement.md) is accepted.

**Precedence:** [`distribution-and-enforcement.md`](distribution-and-enforcement.md) wins on all behavior and architectural boundaries.

---

## Notes Surfaced During Design

### 1. Existing Tree Baseline (verified 2026-12-06)
- `SPEC.md` (v0.2 Draft) is already written and committed.
- `schemas/decision-envelope.schema.json` + 4 examples in `examples/` + `scripts/validate_examples.py` are working and passing.
- `cmd/clicheck/main.go`, `internal/check/`, and `internal/envelope/` are working and passing (`go test ./...`, self-conformance L1–L3, and live `yolo --level 1` probe).
- `docs/seed/SKILL.draft.md` is the older v0.1 skill draft; needs updating to reflect all Four Pillars before moving to `skills/agent-cli-design/SKILL.md`.

### 2. `pkg/decision` & `pkg/clitest` Extraction Sketch
- Move `internal/envelope` → `pkg/decision` (exporting `DecisionEnvelope`, `DownstreamOutput`, `ParseAndValidate`, `Validate`, and adding `Render(w io.Writer, jsonMode bool)` + `ActionResult` for streaming-vs-JSON action verbs).
- Add `pkg/clitest` wrapping `internal/check` and exposing `AssertZeroSideEffects`, `AssertNoANSI`, `AssertHintsResolve`, and `AssertConformance`.
- Keep `go.mod` at **zero external dependencies** (Go stdlib only).

### 3. `clicheck` Linter Enhancements to Plan
- Support a default `clicheck.json` discovery in cwd when `--probes` is omitted at L2/L3.
- Add L1 check: bare-parent / unknown-subcommand exits non-zero (Constitution Inv. 1).
- Add L1 check: optional `--output json` / `--json` probe on a read-only verb (e.g. `version --output json`) verifying valid JSON and zero ANSI on stdout.
- Add `--timeout` flag (default `10s`).
- Add `clicheck init` (or `clicheck probes --example`) to scaffold a starter `clicheck.json` for a repo.

### 4. YOLO Pack Layout Reference
- Blocked on [OQ-2](distribution-and-enforcement.md#oq-2) — whether to use `tillr`'s `pack.json` lazy-build launcher pattern or `pack.toml` + release binary.
- Skill path: `skills/agent-cli-design/SKILL.md` (must follow `agentskills.io` frontmatter: `name`, `description`).
- Check `yolo pack check` on the host once scaffolded to verify pack declarations.

### 5. Static Webpage Sketch
- Blocked on [OQ-1](distribution-and-enforcement.md#oq-1) (final site/project name) and [OQ-3](distribution-and-enforcement.md#oq-3) (zero-dep generator vs Astro Starlight).
- Must publish `/index.html`, `/spec/`, `/schemas/decision-envelope.schema.json`, `/examples/`, `/llms.txt`, and `/llms-full.txt` from one build command, wired to `.github/workflows/pages.yml`.

### 6. First Dogfood Targets
- Add sample `clicheck.json` probe files (or run ad-hoc probes) against:
  1. `yolo` (already passes L1; probe `yolo access --json` / `yolo config check --json`)
  2. `tillr` (L1 + L2 JSON probes)
  3. At least one Python CLI (e.g., `cyclopts`/`typer` L1 + `--json` probe)
