---
title: "Distribution, Enforcement, and Webpage Architecture"
status: in-review
stage: DESIGN
next: "Rule OQ-1, OQ-2, and OQ-3, then complete the companion implementation plan."
depends-on:
  - ../research/agent-cli-landscape.md
  - ../research/portfolio-cli-patterns.md
  - ../brainstorming/direction.md
---

# Distribution, Enforcement, and Webpage Architecture

**Status:** 2026-12-06 — initial design drafted from the v0.2 specification (`SPEC.md`) and working `clicheck` prototype.

> **In short.** Package this repository as a standalone, "works well with `matt-craft`" standard that delivers four synchronized artifacts from one source of truth: a black-box conformance linter (`clicheck`), zero-parser Go test/rendering helpers (`pkg/decision` + `pkg/clitest`), a YOLO pack (`agent-cli-design` skill + `clicheck` on `PATH`), and a static webpage + `/llms.txt` generated directly from `SPEC.md`, `schemas/`, and `examples/`.

**Needs your ruling:** [OQ-1](#oq-1), [OQ-2](#oq-2), [OQ-3](#oq-3).

**Reads with:** [`distribution-and-enforcement-plan.md`](distribution-and-enforcement-plan.md) (companion seed — not yet a build hand-off), [`SPEC.md`](../../SPEC.md), [`agent-cli-landscape.md`](../research/agent-cli-landscape.md), [`portfolio-cli-patterns.md`](../research/portfolio-cli-patterns.md).

---

## 1. Architectural Boundary: Enforcement & Linting, Never Parsing

Every target repository already owns its CLI parser (`cobra`, `cyclopts`, stdlib `flag`, `clap`, etc.). Introducing a CLI framework would kill adoption on contact.

Therefore, this repository **strictly owns specification, enforcement, linting, and wire-contract helpers**:
- **In scope:** black-box binary conformance checking, Go `testing.T` assertion helpers, `DecisionEnvelope` schema validation & human/JSON rendering, agent design skill, and human-facing documentation site.
- **Forbidden:** flag-parsing frameworks, command-tree routers, `cobra`/`cyclopts` wrappers, or mandatory global exit-code tables that break existing binaries.

It lives in its **own standalone repository** rather than inside `matt-craft`. `matt-craft` remains pure Markdown engineering craft with no build step; this repo is a versioned software artifact (Go module, compiled linter, JSON Schema, GitHub Pages site) that pairs with `matt-craft` and `happy-path-principle` as a "works well with" companion.

---

## 2. Four Synchronized Deliverables (Single Source of Truth)

### 2.1 `clicheck` — Language-Agnostic Black-Box Conformance Linter

A compiled, zero-dependency Go binary (`cmd/clicheck/`) that verifies **any** CLI binary (Go, Python, Rust, TypeScript, shell) black-box in CI:

- **Input:** target binary path + conformance level (`1`, `2`, or `3`) + optional per-repo `clicheck.json` probe manifest.
- **Checks:**
  - **Level 1 (Self-Documenting & Honest):** `--help` exits `0` with `Usage:` and concrete examples; zero ANSI escapes on piped `stdout` under `NO_COLOR=1`; zero files written into isolated empty `HOME`, `XDG_*`, and `cwd`; bare-parent/unknown-command exits non-zero.
  - **Level 2 (Machine-Discoverable):** `__schema` (CLI Schema v1 root fields: `schemaVersion == 1`, `name`, `version`) or configured discovery command (e.g. `docs --output json`) exits `0`, emits strict JSON with zero ANSI/banners, and writes zero files.
  - **Level 3 (Governed Preflight & Handoff):** executes each `explain`/`why` probe in `clicheck.json`, validates `DecisionEnvelope` (standalone or embedded under `data` / `error.details.decision_envelope`), enforces all conditional invariants (`actor` ↔ `*_next`, `downstream-hook` ↔ `downstream.trusted == false`, `policy` + `standing == active` ↔ `allow`), rejects forbidden bypass flags (`--force`, `--no-verify`), and verifies **hint truth** (every command in `agent_next` resolves on `PATH` or via `<bin> <subcmd> --help`).
- **Output:** one typed `Report` struct projected into human table, `--output json`, and exit code (`0` iff `failed == 0`; `1` on conformance failure; `2` on usage/config error). Never false-green.
- **Degenerate inputs:** missing binary → single `binary-resolvable` failure with fix; Level 3 with no `--probes` → explicit failure naming `--probes`; malformed `clicheck.json` → exit `2` with parse error; hung target command → killed after configurable timeout (default `10s`).

### 2.2 Zero-Parser Go Enforcement Packages (`pkg/decision` & `pkg/clitest`)

Two tiny, stdlib-only Go packages importable by Go CLIs (`yolo-jail`, `tillr`, `swarf`, `vantage`, or any external Go tool) with zero external dependencies:

- **`pkg/decision`** (promoted from `internal/envelope`):
  - `DecisionEnvelope` and `DownstreamOutput` structs matching `schemas/decision-envelope.schema.json`.
  - `ParseAndValidate(raw []byte)` and `Validate(*DecisionEnvelope)`.
  - `Render(w io.Writer, jsonMode bool)` — emits either strict JSON or a crisp human block (`Decision / Layer / Why / Next`).
  - `ActionResult` helper so action verbs stream human status lines in table mode and emit one valid JSON object in JSON mode.
- **`pkg/clitest`** (unit-test enforcement helpers taking `*testing.T`):
  - `AssertZeroSideEffects(t, bin, args...)` — runs compiled binary in isolated empty `HOME`/`XDG_*`/`cwd` and fails if any file is created.
  - `AssertNoANSI(t, stdout)` — fails on escape sequences in non-TTY / JSON output.
  - `AssertHintsResolve(t, bin, hints []string)` — black-box hint-truth assertion for `status`/`doctor`/`intro`/refusal hints.
  - `AssertConformance(t, opts)` — invokes `internal/check.Run` directly inside `go test`.

### 2.3 YOLO Pack Distribution (`skills/agent-cli-design/SKILL.md` + `clicheck`)

Shipping this repository as a YOLO pack lets any workspace opt in with one pack line and immediately receive:
1. **`skills/agent-cli-design/SKILL.md`** — covering all Four Pillars, the CLI-vs-MCP decision rule, and the `clicheck` verification loop, explicitly linked as a companion to `happy-path-principle`.
2. **`clicheck` on `PATH`** — so agents can run `clicheck check <bin> --level 1|2|3` directly while building or reviewing CLIs in any language.

### 2.4 Human & Agent Static Webpage (`site/` + `/llms.txt`)

A clean, fast static site published via GitHub Pages that explains the Four Pillars to humans and exposes `/llms.txt` + `/schemas/decision-envelope.schema.json` for agents:
- **Single-source build rule:** The site generator reads directly from `SPEC.md`, `schemas/decision-envelope.schema.json`, and `examples/*.json` at build time. Hand-copied spec prose in `site/` is forbidden so the webpage cannot drift from the normative spec.
- **Content structure:**
  - Landing page: core thesis (CLI vs MCP), the Four Pillars at a glance, concrete before/after examples from real Go and Python CLIs, and a 30-second `clicheck` quickstart.
  - Full Specification page (rendered from `SPEC.md`).
  - Schema & Examples page (rendered from `schemas/` and `examples/`).
  - `/llms.txt` and `/llms-full.txt` for agent consumption.

---

## 3. What Done Looks Like

1. Running `clicheck check <bin> --level 1|2|3 --probes clicheck.json` against at least three real Go/Python binaries (starting with `yolo-jail` and `tillr`) produces truthful pass/fail reports with zero false greens.
2. A Go repository can `go get` `pkg/decision` and `pkg/clitest` with zero transitive dependencies and write a 5-line `go test` conformance gate.
3. Adding this repository as a YOLO pack puts `agent-cli-design` in the agent's skill list and `clicheck` on `PATH`.
4. The GitHub Pages workflow builds cleanly from `SPEC.md` + `schemas/` + `examples/` and publishes both human HTML and `/llms.txt`.

---

## 4. Open Questions

1. 💬 **OQ-1: What is the final public name for the standard, binary, and site?**

   The seed draft used **AOCP** (*Agent-Operable CLI Protocol*), which collides closely with Machine Mode's existing GitHub org (`github.com/agentoperable` / `AOI-CLI`). Renaming before publishing the Go module path, YOLO pack name, and GitHub Pages URL avoids a painful later rename.

   <!-- vantage: question id=OQ-1 leaning="Keep the repo slug or pick a short, distinct noun (e.g., `clicheck` / `cli-contract` / `honest-cli`) rather than `AOCP`, so it does not collide with `agentoperable` / `AOI-CLI`." -->

   _Leaning:_ Keep the repo slug or pick a short, distinct noun (e.g., `clicheck` / `cli-contract` / `honest-cli`) rather than `AOCP`, so it does not collide with `agentoperable` / `AOI-CLI`.

   **Answer:**
   > _(empty — fill in when decided)_

2. 💬 **OQ-2: How should the YOLO pack deliver the `clicheck` binary?**

   Two proven patterns exist in the ecosystem: (a) `tillr`'s lazy-build Go source pack (`pack.json` delivering Go source to `~/.local/share/<tool>` plus a launcher script that compiles once per source digest), or (b) a `pack.toml` pointing at a `mise` / GitHub Release binary. Lazy-build works offline from any git commit with zero release pipeline; release binaries start faster on first call.

   <!-- vantage: question id=OQ-2 leaning="Use the `tillr` lazy-build Go source launcher pattern first so any commit works immediately without a release pipeline; add prebuilt GitHub Releases later when tagging v1.0." -->

   _Leaning:_ Use the `tillr` lazy-build Go source launcher pattern first so any commit works immediately without a release pipeline; add prebuilt GitHub Releases later when tagging v1.0.

   **Answer:**
   > _(empty — fill in when decided)_

3. 💬 **OQ-3: How should the static webpage be built?**

   Options: (a) a tiny zero-dependency Go or Python build script in `scripts/build_site.py` that renders `SPEC.md`, `schemas/`, and `examples/` into clean, self-contained HTML + CSS + `llms.txt` (zero `node_modules`, builds in <1s in any CI or jail), or (b) Astro Starlight (richer docs UI out of the box, like `aclig.dev`, at the cost of a Node/pnpm toolchain).

   <!-- vantage: question id=OQ-3 leaning="Start with a zero-dependency Go/Python static generator (clean typography, dark/light CSS, generated `/llms.txt`) so the repo stays Go+Python only with no Node toolchain." -->

   _Leaning:_ Start with a zero-dependency Go/Python static generator (clean typography, dark/light CSS, generated `/llms.txt`) so the repo stays Go+Python only with no Node toolchain.

   **Answer:**
   > _(empty — fill in when decided)_
