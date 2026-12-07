# Agent-Operable CLI Specification

> **Status:** Active research & architecture design (2026-12-06).

A working specification, schema, and conformance toolkit for **self-documenting, honest, agent-and-human CLIs**.

## Thesis

Most tools do not need an MCP server. A binary on `PATH` has zero startup context tax, zero server lifecycle, and native shell composability — *if* it is built to be self-documenting, honest about state and failures, and explicit about who moves next.

Auditing both the 2026 external spec landscape (`CLI Schema v1`, `CLI Agent Spec`, `Machine Mode / AOI-CLI`, `aclig.dev`) and production Go/Python developer CLIs (including `yolo-jail` and `tillr`) surfaced four coupled pillars:

1. **Progressive, Live-Tree Self-Documentation** — Curated front-door `--help`, opt-in `intro` tour, complete grouped `docs [topic]` (`--output json`), generated `docs --reference` / `__schema` (aligned with CLI Schema v1), and embedded `skill`s — all derived from the live command tree so nothing drifts.
2. **Honest Single-Source Projection** — One typed value renders human table, `--output json`, and process exit code; `actionResult` for streaming/JSON action verbs; never false-green; outcomes are not printed as errors; zero-side-effect read-only probes.
3. **Operational Preflight, Governance & Handoff** — One subject per read-only verb (`doctor` vs `status` vs `info` vs `preflight`/`plan` vs `explain`/`why`); a unified **Decision Envelope** separating `policy` vs `precondition` vs `downstream-hook` vs `state-hold` vs `runtime-fault`, routing `actor` (`agent | human | system`), checking idempotent `standing`, fencing untrusted downstream stderr (`trusted: false`), and prescribing verifiable proofs over bypass flags.
4. **Anti-Rot Mechanical Gates** — Live-tree hint truth tests, isolated empty-`HOME`/`cwd` read-only tests, root-promise tests, and a black-box conformance runner.

## Install

### Homebrew (recommended)

```bash
brew install mschulkind-oss/tap/agent-cli-spec
```

### Go

```bash
go install github.com/mschulkind-oss/agent-cli-spec/cmd/clicheck@latest
```

### From source

```bash
git clone https://github.com/mschulkind-oss/agent-cli-spec
cd agent-cli-spec
mise install
just install
```

## Repository Map

| Path | Purpose |
|---|---|
| [`roadmap.md`](roadmap.md) | **Living roadmap**: priority order, open rulings (`OQ-1`–`OQ-3`), and release milestones for the next agent. |
| [`docs/design/distribution-and-enforcement.md`](docs/design/distribution-and-enforcement.md) | **Architecture design**: `clicheck` linter, zero-parser Go enforcement helpers (`pkg/decision`, `pkg/clitest`), YOLO pack, and static webpage + `/llms.txt` (with companion [plan seed](docs/design/distribution-and-enforcement-plan.md)). |
| [`SPEC.md`](SPEC.md) | **v0.2 Draft Specification**: the Four Pillars and modular L1–L3 conformance levels. |
| [`cmd/clicheck/`](cmd/clicheck/) | **`clicheck`** — zero-dependency Go black-box conformance runner (levels 1–3) that dogfoods the spec itself. |
| [`pkg/decision/`](pkg/decision/) | Zero-dependency Go Decision Envelope validator, renderer, and `ActionResult` streaming-vs-JSON helper. |
| [`pkg/clitest/`](pkg/clitest/) | Zero-dependency Go `testing.T` enforcement helpers (`AssertZeroSideEffects`, `AssertNoANSI`, `AssertHintsResolve`, `AssertConformance`). |
| [`skills/agent-cli-design/SKILL.md`](skills/agent-cli-design/SKILL.md) | Agent authoring skill for building self-teaching CLIs, minimal briefings/skills, and `clicheck` gates. |
| [`docs/research/agent-cli-landscape.md`](docs/research/agent-cli-landscape.md) | 2026 external prior-art survey (`CLI Schema v1`, `CLI Agent Spec`, `Machine Mode`, `aclig.dev`, `ACLI`, `gws`), empirical failure studies (UCL/Nanjing trajectory study, Machine Mode 16-CLI probe), and verdicts. |
| [`docs/brainstorming/direction.md`](docs/brainstorming/direction.md) | Costed, ranked evaluation of 6 candidate directions, standing axioms, and open threads. |
| [`schemas/decision-envelope.schema.json`](schemas/decision-envelope.schema.json) | JSON Schema (draft-07) for the operational Decision Envelope (preflight & runtime refusals). |
| [`examples/`](examples/) | Worked Decision Envelope JSON fixtures covering downstream-hook refusals, active standing, human approval, and system state holds. |
| [`scripts/validate_examples.py`](scripts/validate_examples.py) | Zero-dependency validator verifying all positive and negative Decision Envelope test cases. |

## Verification

```bash
just done
go run ./cmd/clicheck check yolo --level 1
```
