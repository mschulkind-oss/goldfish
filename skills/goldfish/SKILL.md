---
name: goldfish
description: "Design, retrofit, or review a CLI so humans and coding agents can pick it up cold and use it smoothly without fumbling. Covers self-teaching --help/docs, Unix composability, honest JSON/exit-code projection, structured refusals, minimal briefing/skill packaging, and mechanical anti-rot tests."
---

# Goldfish: Designing CLIs You Can Use Cold

**Guiding principle:** *Build for humans and the agents will follow.* Every coding agent starts a fresh session with zero memory of your tool — and most humans forget your flags two weeks later too. If a binary teaches itself cleanly, composes cleanly, and never lies, both get value on the first try instead of burning turns debugging the tool.

## When to Build a CLI Instead of an MCP Server

Default to a plain binary on `PATH` whenever the tool runs locally or wraps local/HTTP APIs:
- Zero always-on context tax (tools don't bloat the system prompt until invoked).
- Zero daemon/server lifecycle to supervise.
- Humans can run the exact same commands directly in a terminal without a harness playground.
- Commands compose with pipes (`toolA --json | jq ... | toolB`) out of the box.

Reach for MCP only when you genuinely need persistent stateful subscriptions, push notifications, or interactive OAuth managed by the host client.

## The Two Discovery Layers

### Layer A: Bare `PATH` Floor (the binary carries the weight)
Assume the user or agent only knows the binary's name. Every capability must be discoverable from the binary itself:

1. **Curated front-door `--help`:** Show only the 4–6 daily commands in task order, plus at least 2 concrete runnable examples, and a pointer to `<tool> docs`. Pull descriptions from the live command definitions so they cannot drift. Never dump 30 subcommands at the root.
2. **Complete index (`docs [topic]`):** List every command grouped by *what the user is doing* (not internal package layout). Support `docs --output json` (and/or `__schema`) so an agent can inspect the full command tree in one call.
3. **Generated reference (`docs --reference`):** Emit flags, types, defaults, and examples from the live command tree rather than hand-maintained markdown that goes stale.
4. **Honest single-source projection & composability:**
   - One typed struct renders human output, `--output json` (or `--json`), and the process exit code.
   - **Never false-green:** unknown subcommands, missing args, and failed actions must exit non-zero (e.g., `2` for usage, `1` for runtime fault, `4` for policy/precondition refusal).
   - **Composable pipes:** keep `stdout` strictly data (no banners, spinners, or status prose) and route diagnostics to `stderr`. Accept piped `stdin` (and `-`) where a verb takes input, and never hang waiting on interactive prompts when `stdin` is not a TTY.
   - **Action verb duality:** stream human progress lines in table mode, but buffer them and emit *one* strict UTF-8 JSON object in JSON mode (see `pkg/decision.ActionResult`).
   - **Clean pipes:** emit zero ANSI escape sequences when stdout is not a TTY or `NO_COLOR` is set.
   - **Zero side effects on read-only verbs:** `--help`, `version`, `docs`, `__schema`, `status`, `doctor`, and `explain`/`plan` must never create config files, caches, or dot-folders.

### Layer B: Minimal Briefing & Skills (when packaged)
When shipping a CLI inside a **YOLO pack**, **Claude plugin**, or repo `AGENTS.md`:
- **Keep always-loaded briefings tiny (1–3 lines):** State *what the tool is for*, *when to reach for it*, and the entry command (`<tool> --help` or `<tool> docs --output json`).
- **Never copy flags or subcommand lists into briefings:** They bloat context on every turn and rot as soon as the binary changes. Let the binary own the live reference.
- **Put multi-step workflows in on-demand skills:** Only load workflow recipes (e.g., release flow, incident triage) when the task matches — not on every session.

## Structured Refusals & Handoff (for tools with boundaries)

When a command is blocked by policy, a precondition, a downstream hook, or a state hold:
- Separate **what** blocked it (`policy | precondition | downstream-hook | state-hold | runtime-fault`) from **who moves next** (`agent | human | system`).
- Provide exact runnable next commands in `agent_next` or `human_next` — never leave the caller guessing.
- **Never suggest bypass flags** (`--force`, `--no-verify`) in refusal hints; prescribe the verifiable proof or fix command instead.
- **Fence untrusted external output:** When relaying stderr from a git hook or subprocess, mark it explicitly as external/untrusted (`downstream.trusted = false`).
- Check standing idempotently: if a grant or precondition is already `active`, do not ask for it again.

In Go, import `github.com/mschulkind-oss/goldfish/pkg/decision` (`DecisionEnvelope`, `Render`, `Validate`, `ActionResult`) without changing your CLI parser.

## Mechanical Anti-Rot Verification

Never rely on prose reviews to keep CLI ergonomics from rotting. Gate every change mechanically:

1. **Black-box conformance probe:**
   ```bash
   goldfish check ./mycli --level 1
   goldfish check ./mycli --level 3 --probes goldfish.json
   ```
   Run `goldfish init` to scaffold a starter `goldfish.json`.
2. **In-test Go assertions (`github.com/mschulkind-oss/goldfish/pkg/clitest`):**
   - `clitest.AssertZeroSideEffects(t, bin, "--help")` — fails if any file is written in empty `HOME`/`XDG_*`/`cwd`.
   - `clitest.AssertNoANSI(t, stdout)` — fails on stray color escapes.
   - `clitest.AssertHintsResolve(t, bin, hints)` — proves every command hint printed by your CLI actually resolves via `--help`.
   - `clitest.AssertConformance(t, clitest.ConformanceOptions{Binary: bin, Level: 2})` — runs the full black-box probe inside `go test`.
