# Goldfish

Every coding agent starts a fresh session with no memory of your CLI. Most people forget your flags two weeks later, too. When a tool dumps forty subcommands into `--help`, prints vague errors, or exits `0` after printing `FAIL`, both humans and agents spend their time guessing how to drive the tool instead of finishing the job.

For local developer tools, a plain executable on `PATH` avoids the overhead of an MCP server (a Model Context Protocol server that exposes tools over JSON-RPC). You can run the binary in a terminal, pipe it into `jq`, or hand it to an agent without stuffing tool descriptions into every prompt. When you need persistent subscriptions, push notifications, or host-managed OAuth, MCP still wins. For ordinary commands, a self-documenting CLI is simpler to build and test.

Goldfish is a specification, a conformance checker, an agent skill, and four zero-dependency Go packages for CLIs that a person or an agent can use on the first try from `--help` alone.

## See It Run

Run `goldfish check` against any CLI executable (Go, Rust, Python, Bash). Goldfish executes the binary inside a fresh, empty `HOME`, working directory, and XDG config, cache, state, and data directories with `NO_COLOR=1` (the convention for disabling terminal color), then reports what passed and how to fix each failure.

Try it on `git` with no install step (requires Go 1.24+; non-Go users can install via Homebrew below):

```text
$ go run github.com/mschulkind-oss/goldfish/cmd/goldfish@latest check git --level 2
goldfish git (level 2)
  [PASS] l1-help-usage                  --help exited 0 and printed usage text to stdout
  [PASS] l1-help-no-ansi                --help emitted no ANSI escape sequences when piped with NO_COLOR=1
  [PASS] l1-help-no-side-effects        --help wrote zero files to isolated HOME and cwd
  [PASS] l1-help-examples               --help includes concrete invocation examples
  [PASS] l1-unknown-subcommand-nonzero  unknown subcommand exited non-zero (1) with zero side effects
  [FAIL] l2-discovery-json              all discovery probes failed: [__schema] exit=1 (git: '__schema' is not a git command. See 'git --help'.); [docs --output json] exit=1 (git: 'docs' is not a git command. See 'git --help'.); [docs --json] exit=1 (git: 'docs' is not a git command. See 'git --help'.); [--schema] exit=129 (unknown option: --schema)
         fix: Implement `<tool> __schema` (CLI Schema v1), `docs --output json`, or `--schema` exiting 0 with valid JSON on stdout (single-verb scripts may target Level 1).

Summary: 5 passed, 1 failed
```

`git` passes every Level 1 check cleanly. It only fails Level 2 (`goldfish` exits `1`) because `git` does not expose a JSON command tree.

Once installed, you can check whole directories, interpreted scripts, and custom Level 3 probes, or run optional checks for unattended batch tools (all explained below):

```bash
goldfish check --dir ./bin --level 2 --output json
goldfish check --level 1 -- python3 scripts/mytool.py
goldfish init                                        # writes a starter goldfish.json
goldfish check ./mytool --level 3 --probes goldfish.json
goldfish check ./mytool --level 2 --good-citizen
```

## Two Rules Behind the Design

1. **Generate help from the code, not from hand-edited docs.** Keep root `--help` short (4 to 8 daily commands plus runnable examples) and pull every description from the command definitions compiled into the binary. Expose the full command list on demand via `docs`, `docs --output json`, or `__schema` (a JSON command-tree endpoint) so documentation never drifts from the code.
2. **Keep agent prompts tiny.** When you ship a CLI to a coding agent (via `AGENTS.md`, a Claude plugin, or a [`yolo-jail`](https://github.com/mschulkind-oss/yolo-jail) pack), add a 1-to-3-line note that names what the tool does and points to `--help` or `docs --output json`. Put multi-step workflows in an on-demand [skill file](skills/goldfish/SKILL.md) instead of pasting flag tables into every session's system prompt.

## Install

If you install with Go or build from source, you need Go 1.24 or later.

```bash
# Homebrew
brew install mschulkind-oss/tap/goldfish

# Go
go install github.com/mschulkind-oss/goldfish/cmd/goldfish@latest

# From source
git clone https://github.com/mschulkind-oss/goldfish
cd goldfish
go build -o ./goldfish ./cmd/goldfish
```

### Use with Coding Agents

- **Any agent:** Point your agent at [`llms.txt`](llms.txt) for a short summary, or [`skills/goldfish/SKILL.md`](skills/goldfish/SKILL.md) when designing or retrofitting a CLI.
- **Claude Code:** Load this repository as a Claude plugin via [`.claude-plugin/plugin.json`](.claude-plugin/plugin.json).
- **YOLO pack (`yolo-jail`):** Add `mschulkind-oss/goldfish` as a pack in your [`yolo-jail`](https://github.com/mschulkind-oss/yolo-jail) workspace config (`pack.toml` installs the `goldfish` binary, the 2-line briefing in [`briefing/goldfish.md`](briefing/goldfish.md), and the authoring skill).

## Conformance Levels

[`SPEC.md`](SPEC.md) defines three incremental levels. Pick the lowest level that fits your tool:

- **Level 1 (Every CLI): Self-Documenting and Honest.** Every command supports `--help` with concrete examples. Primary output goes to `stdout` and diagnostics go to `stderr`. When piped or when `NO_COLOR` is set, the tool drops ANSI color codes. When given an unknown subcommand or a failing check, it exits non-zero. Read-only commands (`--help`, `version`, `docs`) write zero files.
- **Level 2 (Multi-Command CLIs): Machine-Discoverable.** Everything in Level 1, plus a read-only JSON command tree returned by `__schema` ([CLI Schema v1](https://cli-schema.github.io/cli-schema/spec/v1/)) or `docs --output json`. Commands that change state support `--dry-run`. Single-verb scripts can stop at Level 1 or accept `--schema`.
- **Level 3 (Guarded or Stateful CLIs): Preflight and Handoff.** Everything in Level 2, plus read-only preflight commands (commands that check whether an action will succeed without running it, such as `explain`, `why`, or `policy explain`) and structured JSON refusals. When an action is blocked or needs human approval, the tool emits a **Decision Envelope** (defined in [`schemas/decision-envelope.schema.json`](schemas/decision-envelope.schema.json)). A Decision Envelope records what blocked the action, names who acts next (`agent`, `human`, or `system` when an automated worker is already clearing the hold), lists exact recovery commands, and, when a subprocess or hook refuses, wraps its raw output in a `downstream` object marked `"source": "external"` and `"trusted": false` so an agent does not mistake external error text for instructions.

Here is [`examples/human-approval-required.json`](examples/human-approval-required.json) (with the optional `details` object omitted):

```json
{
  "schema_version": 1,
  "decision": "ask",
  "layer": "policy",
  "why": "Workspace mount ~/code/reference-docs:/ctx/reference-docs was added to yolo-jail.toml and requires host operator approval before taking effect.",
  "actor": "human",
  "agent_next": [],
  "human_next": [
    "cd /path/to/workspace && yolo config apply"
  ],
  "standing": "missing",
  "side_effects": "none"
}
```

See [`examples/downstream-hook-refusal.json`](examples/downstream-hook-refusal.json) for a refusal that wraps untrusted subprocess stderr with `"trusted": false`.

`SPEC.md` also defines rules that `goldfish check` cannot test from outside the binary yet, such as `--dry-run` on commands that change state and `stdout`/`stderr` separation on normal commands.

### Unattended and Batch CLIs (`GOOD-CITIZEN.md`)

When a tool runs unattended, builds large caches, or runs inside restricted containers, [`GOOD-CITIZEN.md`](GOOD-CITIZEN.md) offers opt-in guidance. It covers separating user data from rebuildable caches, keeping shared caches free of secrets, bounding disk growth, honoring Linux cgroup limits, and reaping child processes on `SIGTERM`.

Passing `--good-citizen` to `goldfish check` runs up to five advisory checks:

- Exiting `0` on `--help` (and matched Level 2 discovery) when `HOME` and `XDG_CACHE_HOME` are read-only.
- Exposing `doctor --json` for host capability checks.
- Exposing `paths --json` or `info --json` for storage locations.
- Documenting automatic retention caps in `gc --help` or `prune --help` when the tool exposes `gc` or `prune` (on `main`; not yet in `v0.1.0`).
- Reaping child processes on `SIGTERM` when `shutdown_probe` is configured in `goldfish.json`.

Passing checks print `[PASS]`. Misses print advisory `[WARN]` lines that never fail a Level 1 to 3 gate.

## Go Packages and Language-Neutral Schemas

Writing in Python, Rust, or another language? Start with the draft-07 JSON Schemas in [`schemas/`](schemas/) and the validated fixtures in [`examples/`](examples/).

If you write in Go, every package under `pkg/` has zero external dependencies and works with any flag parser:

| Package | Purpose |
|---|---|
| [`pkg/decision`](pkg/decision/) | Validate and render Decision Envelopes, records of which policy rules matched a decision (`PolicyTrace`, [`SPEC.md` §4.4](SPEC.md#44-policy-queryability--introspection-policy-backed-l3-clis)), and `ActionResult` (streams human lines in terminal mode, emits one JSON object in JSON mode). |
| [`pkg/schema`](pkg/schema/) | Build and validate CLI Schema v1 (`__schema`) documents. |
| [`pkg/provenance`](pkg/provenance/) | Format and validate `provenance`, `trust`, and `sensitivity` badges for external or private data, such as `[provenance=github:issue trust=untrusted sensitivity=public]` ([`SPEC.md` §3.6](SPEC.md#36-data-provenance-trust--sensitivity-hints-cross-boundary-output)). |
| [`pkg/clitest`](pkg/clitest/) | `testing.TB` assertions (`AssertZeroSideEffects`, `AssertNoANSI`, `AssertHintsResolve`, `AssertConformance`) for enforcing CLI contracts in CI. |

## Also in This Repository

- [`cmd/goldfish/`](cmd/goldfish/): Source for the `goldfish` CLI (`check`, `init`, `explain`, `docs`, `version`, `__schema`), which passes its own Level 2 checks.
- [`schemas/`](schemas/): Draft-07 JSON Schemas for Decision Envelopes, CLI Schema v1, data provenance, and `doctor --json` capability reports.
- [`examples/`](examples/): Worked JSON fixtures verified by [`scripts/validate_examples.py`](scripts/validate_examples.py).
- [`roadmap.md`](roadmap.md): Current status, settled design decisions, and planned work.
- [`docs/reference/related-work.md`](docs/reference/related-work.md): External prior art (AWS Cedar policy engine, CaMeL prompt-injection defense paper, `statemap` state-machine tool, and related CLI standards).
- [`docs/reference/release-process.md`](docs/reference/release-process.md): Release gate that checks an exact commit before tagging, plus the `CHANGELOG.md` contract.

## Development

Run the full local verification suite (Go formatting, `go vet`, `staticcheck`, Go tests, Python schema checks, and changelog validation) and run `goldfish` against itself:

```bash
just done
go build -o ./bin/goldfish ./cmd/goldfish
./bin/goldfish check ./bin/goldfish --level 2
```

If you do not use `just` or `mise`, run `go vet ./...`, `go test ./...`, `python3 scripts/validate_examples.py`, and `sh scripts/test-changelog-section.sh`.

## Tools That Shaped Goldfish

Goldfish is standalone and works with any CLI. These sibling open-source tools shaped its patterns or helped test and refine the spec:

- [`yolo-jail`](https://github.com/mschulkind-oss/yolo-jail): Container and Seatbelt sandboxes for coding agents; source of the Decision Envelope and agent-vs-human handoff model.
- [`tillr`](https://github.com/mschulkind-oss/tillr): Local task queue and verification pipeline for coding agents; shaped the batch-tool storage and retention guidance.
- [`flapboard`](https://github.com/mschulkind-oss/flapboard): Local cross-agent ticketing and discussion hub; shaped the onboarding hints and watch-output conventions.
- [`vantage`](https://github.com/mschulkind-oss/vantage): Local Markdown viewer and `vantage-check` CLI.
- [`tokenbadger`](https://github.com/mschulkind-oss/tokenbadger): Local LLM spend, quota, and activity ledger.

## Status and License

Latest tagged release: `v0.1.0` (`SPEC.md` is currently a `v0.2` draft). Licensed under [Apache-2.0](LICENSE).
