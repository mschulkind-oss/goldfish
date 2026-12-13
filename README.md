# Goldfish

**Design CLIs for users with zero memory.**

Every coding agent starts a fresh session with no idea how your tool works. Most humans forget your flags two weeks later, too. When a CLI hides features, dumps thirty subcommands into `--help`, or fails vaguely, you end up debugging *how to use the tool* instead of getting the value out of it.

**Build for humans and the agents will follow.** A plain binary on `PATH` needs no MCP server, no background daemon, and no always-on prompt bloat — humans can run it directly in a terminal, pipe tools together, and hand the exact same binary to an agent.

Goldfish is a small, practical standard (plus an agent skill, zero-dependency Go helpers, and a black-box conformance runner) built around two ideas:

1. **The binary carries the weight.** Point an agent (or a forgetful human) at a tool on `PATH` and it teaches itself cleanly: a short front-door `--help` with real examples, a complete `docs` index (`--output json` / `__schema`), clean pipe composability, honest exit codes, zero side effects on read-only commands, and clear next steps when something blocks or needs a human.
2. **Packages stay tiny.** When you ship a tool as a YOLO pack, Claude plugin, or `AGENTS.md` note, inject a 1–3 line briefing and put workflows in on-demand skills. Never copy flag tables into prompts — the live binary is the source of truth.

## Install

### Homebrew (recommended)

```bash
brew install mschulkind-oss/tap/goldfish
```

### Go

```bash
go install github.com/mschulkind-oss/goldfish/cmd/goldfish@latest
```

### From source

```bash
git clone https://github.com/mschulkind-oss/goldfish
cd goldfish
mise install
just install
```

### As a YOLO pack or Claude plugin

Add this repository as a YOLO pack (ships the `goldfish` skill, a 2-line briefing, and the `goldfish` binary on `PATH`), load it as a Claude plugin via `.claude-plugin/plugin.json`, or point any agent at [`llms.txt`](llms.txt).

## Quick Check

Run black-box conformance checks against any binary on `PATH` (Go, Python, Rust, Bash — anything):

```bash
goldfish check ./mycli --level 1
goldfish init
goldfish check ./mycli --level 3 --probes goldfish.json
```

## Repository Map

| Path | Purpose |
|---|---|
| [`llms.txt`](llms.txt) | Compact agent-facing summary and quick start. |
| [`SPEC.md`](SPEC.md) | Normative specification (L1–L3 conformance levels). |
| [`GOOD-CITIZEN.md`](GOOD-CITIZEN.md) | Opt-in, directional good-neighbor recommendations for batch, background, and unattended CLIs. |
| [`skills/goldfish/SKILL.md`](skills/goldfish/SKILL.md) | Agent authoring skill for building and retrofitting Goldfish CLIs. |
| [`pack.toml`](pack.toml) | YOLO pack manifest (skill, minimal briefing, and `goldfish` binary build recipe). |
| [`cmd/goldfish/`](cmd/goldfish/) | **`goldfish`** — zero-dependency Go black-box conformance runner (L1–L3) that dogfoods the spec itself. |
| [`pkg/decision/`](pkg/decision/) | Zero-dependency Go Decision Envelope validator, renderer, and `ActionResult` streaming-vs-JSON helper. |
| [`pkg/provenance/`](pkg/provenance/) | Zero-dependency Go helper for cross-boundary `provenance`, `trust`, and `sensitivity` hints and badges. |
| [`pkg/schema/`](pkg/schema/) | Zero-dependency Go CLI Schema v1 (`__schema`) builder and validator for stdlib Go CLIs. |
| [`pkg/clitest/`](pkg/clitest/) | Zero-dependency Go `testing.T` enforcement helpers (`AssertZeroSideEffects`, `AssertNoANSI`, `AssertHintsResolve`, `AssertConformance`). |
| [`schemas/decision-envelope.schema.json`](schemas/decision-envelope.schema.json) | JSON Schema (draft-07) for structured preflight and refusal envelopes. |
| [`schemas/cli-schema-v1.schema.json`](schemas/cli-schema-v1.schema.json) | JSON Schema (draft-07) for L2 `__schema` discovery (`CLI Schema v1`). |
| [`schemas/data-provenance.schema.json`](schemas/data-provenance.schema.json) | JSON Schema (draft-07) for cross-boundary `provenance`, `trust`, and `sensitivity` hints. |
| [`schemas/doctor.schema.json`](schemas/doctor.schema.json) | JSON Schema (draft-07) for Good Citizen `doctor --json` capability and `paths` reports. |
| [`examples/`](examples/) | Worked Decision Envelope, CLI Schema v1, Data Provenance, and Doctor JSON fixtures verified by [`scripts/validate_examples.py`](scripts/validate_examples.py). |
| [`roadmap.md`](roadmap.md) | Current status, settled architecture rulings, and next milestones. |
| [`docs/reference/related-work.md`](docs/reference/related-work.md) | External design inspiration (AWS Cedar / Lean 4, CaMeL, `statemap`, sibling CLI specs). |
| [`docs/reference/release-process.md`](docs/reference/release-process.md) | Exact-commit pre-tag release gate (`just release`, `tools/release-gate/`, `CHANGELOG.md`). |
| [`docs/research/agent-cli-landscape.md`](docs/research/agent-cli-landscape.md) | 2026 prior-art survey (`CLI Schema v1`, `CLI Agent Spec`, `Machine Mode`, `aclig.dev`) and empirical failure studies. |

## Development

```bash
just done
go run ./cmd/goldfish check yolo --level 1
```

## Public Open-Source Tools

These public open-source tools influenced Goldfish's ideas and work well with it. Goldfish itself is standalone — you don't need to use any of them to adopt the standard or borrow the patterns that fit your tool:

- [`yolo-jail`](https://github.com/mschulkind-oss/yolo-jail) — Declarative per-workspace coding agent environments, pack system, credential brokers, and confinement (containers, Seatbelt, host).
- [`tillr`](https://github.com/mschulkind-oss/tillr) — Autonomous agentic software development pipeline (queue, drain loop, fast/heavy gate, squash lander, Observatory UI, and watch rules).
- [`flapboard`](https://github.com/mschulkind-oss/flapboard) — Local-first cross-agent ticketing, branching discussions, and feedback hub.
- [`vantage`](https://github.com/mschulkind-oss/vantage) — Local Markdown viewer with live reload, Git awareness, document review, planning board, and `vantage-check` CLI.
- [`tokenbadger`](https://github.com/mschulkind-oss/tokenbadger) — Local-first LLM usage ledger, spend/quota tracking, performance analytics, and live agent activity monitor.
- [`waykeeper`](https://github.com/mschulkind-oss/waykeeper) — Declarative session manager for Sway/Wayland.
