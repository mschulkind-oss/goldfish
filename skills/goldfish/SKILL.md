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
   - **Never false-green:** unknown subcommands, missing args, and failed actions must exit non-zero (e.g., `2` for usage, `1` for runtime fault, `4` for policy/precondition refusal). In `status`/`why`/dashboard summaries with an active scope or cutoff, never blur in-scope stuck faults into a flat map alongside a larger out-of-scope/deferred bucket — separate them structurally, lead with a clear goal-status verdict, and pair non-zero stuck buckets with the drill-down command.
   - **Composable pipes:** keep `stdout` strictly data (no banners, spinners, or status prose) and route diagnostics to `stderr`. Accept piped `stdin` (and `-`) where a verb takes input, and never hang waiting on interactive prompts when `stdin` is not a TTY.
   - **Action verb duality:** stream human progress lines in table mode, but buffer them and emit *one* strict UTF-8 JSON object in JSON mode (see `pkg/decision.ActionResult`).
   - **Clean pipes:** emit zero ANSI escape sequences when the target stream (`stdout` for primary output, `stderr` for progress) is not a TTY or when `NO_COLOR` is set.
   - **Zero side effects on read-only verbs:** `--help`, `version`, `docs`, `__schema`, `status`, `doctor`, and `explain`/`plan` must never create config files, caches, or dot-folders.

### Layer B: Minimal Briefing & Skills (when packaged)
When shipping a CLI inside a **YOLO pack**, **Claude plugin**, or repo `AGENTS.md`:
- **Keep always-loaded briefings tiny (1–3 lines):** State *what the tool is for*, *when to reach for it*, and the entry command (`<tool> --help` or `<tool> docs --output json`).
- **Never copy flags or subcommand lists into briefings:** They bloat context on every turn and rot as soon as the binary changes. Let the binary own the live reference.
- **Put multi-step workflows in on-demand skills:** Only load workflow recipes (e.g., release flow, incident triage) when the task matches — not on every session.

## Version & Build Identity

Follow the [spec's build provenance guidance](../../SPEC.md#24-version--build-identity-guidance) to help users identify the executable actually running when debugging stale installs or mismatched services:

- **Expose explicit diagnostics:** Offer a discoverable, read-only version command with human and structured output. Include release version, full known source revision in structured output, and explicit clean/dirty/unknown source state. Unknown never means clean; a dirty build's revision does not identify its exact source. Shorten revisions for human output if useful.
- **Embed identity at build time:** Use compiler version-control metadata or explicit build stamps. Preserve unknown for source archives or missing metadata. Never derive the running binary's identity from an arbitrary current checkout, and keep environment-overridden display labels separate from embedded identity.
- **Keep display quiet:** Prefer explicit version/doctor diagnostics and one identity record at long-running startup (or a persistent About view/footer). Avoid per-invocation banners and metadata added to every normal JSON payload. Any optional banner belongs on stderr with an opt-out.
- **Distinguish components and content:** Label client/server or host/jail identities separately. A source-snapshot digest (a content hash), an executable-byte digest, and a launcher/file path identify different things. A live process can outlast an install replacement; hashing the new file at its old path does not identify the running process.
- **Keep extras optional and private:** Target, toolchain, and packaging details can help diagnostics. Do not require build timestamps or expose private repository URLs or source/home paths by default. Separate observation time from build time. Neither revisions nor digests prove authenticated origin. Inspect unfamiliar binaries without executing them where possible; `--version` executes the file.
- **Test supported promises:** Check read-only behavior, parseable/stable structured fields, and explicit unknowns. Cover unrelated checkouts, missing metadata, dirty source, display overrides, wrappers, client/server mismatch, and live executable replacement as applicable. These are tests for the tool's own suite, not existing Goldfish build-identity probes or a mandatory field schema.

## Long-Running, Parallel & Debuggable Commands

These are strong craft guidelines — not rigid visual mandates. The goal is making slow or concurrent commands effortless for a human to watch and easy for both humans and agents to debug:

- **Show signs of life:** Display what is running, progress counts, and elapsed time on `stderr` so nobody wonders whether a command hung.
- **Run independent work in parallel without log walls:** Avoid dumping raw interleaved output from concurrent tasks onto the terminal.
- **Make failures and performance debuggable:** Record and surface elapsed/step timing, persist full output to a log file and print its path on failure, offer `--verbose` (or debug logging) when deeper detail is needed, and expose structured results on request (`--json`).
- **Use color as signal, not decoration:** Color helps humans scan status on a TTY, but never require it — drop color and cursor redraws cleanly when `stderr` is not a TTY, when `NO_COLOR` is set, or in `--json` mode.

### Worked Example: Stacked Live-Tail Progress (`uv` / `yolo-jail` style)

On a TTY, one high-signal pattern for parallel work is a **stacked live-tail** on `stderr`: each active lane shows a 1-line status header (glyph/spinner, lane name, count, elapsed duration) with 2–3 dimmed, indented rolling tail lines underneath:

```text
✓ postgres ready (1.4s)
⠋ building worker (3/5, 12.8s)
    compiling pkg/queue...
    linking cmd/worker...
⠋ running e2e/auth (2/4, 8.2s)
    POST /v1/login -> 200 (42ms)
    verifying refresh token rotation...
```

When each lane finishes, collapse it into a single summary line (with the log path on failure) followed by a concise final summary:

```text
✓ postgres ready (1.4s)
✓ worker built (14.1s)
✗ e2e/auth failed (1/4 failed, 11.3s) — full log: .logs/e2e-auth.log
```

Off-TTY or under `NO_COLOR`, emit clean line-oriented status lines (start/finish/summary, no ANSI cursor control) so CI logs and coding agents get readable, grep-friendly output without polluting `stdout` or `--json`.

## Batch, Background & Unattended Utilities (`GOOD-CITIZEN.md`)

For tools meant to run unattended, saturate CPU/I/O, or manage caches in shared hosts and jails, see [`GOOD-CITIZEN.md`](../../GOOD-CITIZEN.md) for opt-in, directional good-neighbor recommendations (not rigid `MUST`s — multiple implementations fit):
- **Storage tiering, canonical data & shared secret-free caches:** separate canonical/backed-up data (`XDG_DATA_HOME`), config (`XDG_CONFIG_HOME`), runtime state/rebuildable indexes (`XDG_STATE_HOME`), secret-free caches (`XDG_CACHE_HOME`), and ephemeral scratch (`TMPDIR`); report implicit storage paths on init/install (and via read-only `info --json` / `paths --json`, probed by `--good-citizen` `gc-paths-json`) so users and agents know what needs backing up; keep caches resilient to read-only/shared mounts across jails.
- **Bounded disk growth:** enforce default size/age/keep-N caps automatically (plus `statfs` headroom-aware auto-GC on shared volumes, cross-worktree accounting in `gc`/`paths`, and SQLite WAL checkpointing) so unattended tools never require babysitting.
- **Split fetch from work:** let credentialed fetches run on the host into a shared path/cache while jailed runs operate offline (`--offline` / `--from-path`) without host secrets.
- **Permission transparency & OS-native resource hooks:** distinguish required vs. optional capabilities (degrading quietly on `EPERM`/`EROFS`), default `--jobs` from cgroup v2 quotas rather than host `nproc`, reap child process groups on `SIGTERM`, avoid idle writes/polling/hot-loops, and checkpoint long batch jobs (`--resume`).

## Structured Refusals & Handoff (for tools with boundaries)

When a command is blocked by policy, a precondition, a downstream hook, or a state hold:
- Separate **what** blocked it (`policy | precondition | downstream-hook | state-hold | runtime-fault`) from **who moves next** (`agent | human | system`).
- Provide exact runnable next commands in `agent_next` or `human_next` — never leave the caller guessing.
- **Never suggest bypass flags** (`--force`, `--no-verify`) in refusal hints; prescribe the verifiable proof or fix command instead.
- **Fence untrusted external output:** When relaying stderr from a git hook or subprocess, mark it explicitly as external/untrusted (`downstream.trusted = false`).
- Check standing idempotently: if a grant or precondition is already `active`, do not ask for it again.
- **Policy queryability (policy-backed CLIs):** Expose read-only `<tool> policy explain --action <act> [--resource <id>]` (returning a `DecisionEnvelope` with `details.policy.matched_rules`) and `<tool> policy rules` (effective rules scoped to the caller's principal, omitting rules about other principals).
- **Agent–human trust boundaries:** Never silently rewrite host-owned config or broaden trust from an agent or companion UI — surface a calm, copyable host command with plain scope reassurance instead. Prefer narrow scoped opt-ins (per-project/action/SHA) over global switches, keep agent drafts internal-by-default in review queues until approved, and record proposer vs. approver separately.
- **Happy Path onboarding & empty states:** Pair `init`/`adopt`/`doctor` with script-safe forward-pointers on `stderr` (or `next_steps` / `hint` in JSON) so `stdout` stays pipeable, and make empty `list`/`search` states distinguish *nothing configured yet* vs. *filter matched zero* with pre-filled runnable commands (verified with `clitest.AssertHintsResolve`).

In Go, import `github.com/mschulkind-oss/goldfish/pkg/decision` (`DecisionEnvelope`, `PolicyTrace`, `Render`, `Validate`, `ActionResult`) without changing your CLI parser.

## Data Provenance, Trust & Sensitivity Hints

When a CLI surfaces external, synced, private, or cross-trust-boundary data (GitHub comments, inbound email, cross-project tickets, downloaded artifacts), attach lightweight hints in both human and `--json` output:

- **Fields (`schemas/data-provenance.schema.json`):** `provenance` (e.g. `github:issue`, `email:inbound`, `flapboard:comment`, `human`), `trust` (`trusted` | `peer` | `untrusted`), `sensitivity` (`public` | `internal` | `private`), and optional `source_ref`.
- **Human output:** Render `[provenance=<provenance> trust=<trust> sensitivity=<sensitivity>]` as a concise header/inline badge and visually fence `untrusted` payloads beneath it.
- **Collections:** Tag each item individually; any collection-level summary `meta` must use the **most restrictive** tuple (`untrusted` > `peer` > `trusted`; `private` > `internal` > `public`).
- **Go helper:** Use `github.com/mschulkind-oss/goldfish/pkg/provenance` (`Hint`, `Badge`, `Validate`, `MostRestrictive`).

## Mechanical Anti-Rot Verification

Never rely on prose reviews to keep CLI ergonomics from rotting. Gate every change mechanically:

1. **Black-box conformance probe:**
   ```bash
   goldfish check ./mycli --level 1
   goldfish check ./bin/toolA ./bin/toolB --level 2 --output json
   goldfish check --level 1 -- python3 scripts/mytool.py
   goldfish check ./mycli --level 3 --probes goldfish.json --good-citizen
   ```
   Single-verb scripts target Level 1 (multi-command CLIs target Level 2 via `__schema` or `docs --output json`; single-verb scripts may also opt into Level 2 via `--schema`). Run `goldfish init` to scaffold a starter `goldfish.json`.
2. **In-test Go assertions (`github.com/mschulkind-oss/goldfish/pkg/clitest`):**
   - `clitest.AssertZeroSideEffects(t, bin, "--help")` — fails if any file is written in empty `HOME`/`XDG_*`/`cwd`.
   - `clitest.AssertNoANSI(t, stdout)` — fails on stray color escapes.
   - `clitest.AssertHintsResolve(t, bin, hints)` — proves every command hint printed by your CLI actually resolves via `--help`.
   - `clitest.AssertConformance(t, clitest.ConformanceOptions{Binary: bin, Level: 2})` — runs the full black-box probe inside `go test`.
