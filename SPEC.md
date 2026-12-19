# Goldfish Specification — v0.2 Draft

> **Goal:** *Build for humans and the agents will follow.* Make any command-line tool learnable, composable, honest, and safely operable by anyone picking it up cold — knowing **only the binary's name** — with zero startup context tax, zero flag-parser lock-in, and mechanical CI verification.

The keywords **MUST**, **MUST NOT**, **SHOULD**, **SHOULD NOT**, and **MAY** are used as defined in RFC 2119.

---

## 1. Scope & Composition

This specification defines **four coupled pillars** distilled from production agent-and-human CLIs (including `yolo-jail`, `tillr`, and real-world Go/Python developer CLIs) and empirical 2026 failure studies:

1. **Progressive, Live-Tree Self-Documentation** (Pillar 1)
2. **Honest Single-Source Projection** (Pillar 2)
3. **Operational Preflight, Governance & Handoff** (Pillar 3)
4. **Anti-Rot Mechanical Gates** (Pillar 4)

It deliberately **composes** with existing standards rather than duplicating them:
- **Command/parameter schema:** Adopt [CLI Schema v1](https://cli-schema.github.io/cli-schema/spec/v1/) (`<tool> __schema` and/or `<binary>.cli-schema.json` sidecar).
- **Streaming long-running events:** Defer to [Machine Mode (`AOI-CLI`)](https://www.machinemode.io/spec) when unbounded JSONL event streams are required.
- **Failure prose & next-step UX:** Harmonize with the [Happy Path Principle](https://github.com/mschulkind-oss/yolo-jail/blob/main/docs/reference/happy-path-principle.md).
- **Batch & unattended utilities (optional companion):** See [`GOOD-CITIZEN.md`](GOOD-CITIZEN.md) for non-normative, directional recommendations on storage tiering, shared secret-free caches, bounded disk growth, split host-fetch/jail-work flows, permission transparency, and OS-native resource hooks.
- **External inspiration:** See [`docs/reference/related-work.md`](docs/reference/related-work.md) for formal-methods, provenance, and CLI standards that inform Goldfish (AWS Cedar / Lean 4, CaMeL, `statemap`, and sibling CLI specs).

---

## 2. Pillar 1 — Progressive, Live-Tree Self-Documentation

*Principle: Information at the point of need. The live command tree is the single source of truth; anything that restates it by hand will eventually lie.*

### 2.1 Curated Front Door (`--help`)
- Every command and subcommand **MUST** support `--help` (and `-h`), print to `stdout`, and exit `0` with zero side effects.
- For CLIs with more than ~8 top-level commands, root `--help` **SHOULD** be **curated** to the daily loop (4–8 common commands in task order) plus pointers to `docs` and (optionally) `intro`. Descriptions **MUST** be pulled from each command's own definition, never duplicated in a hand-maintained block.
- Every leaf command's `--help` **MUST** include:
  1. One-line summary of what it does and when to use it.
  2. `Usage:` line with positional and flag syntax.
  3. Typed options/arguments with defaults.
  4. **At least two concrete, runnable examples** (real values, not only `<placeholders>`).
  5. Pointers to adjacent commands where relevant (`docs`, `status`, `doctor`, `explain`, `why`).

### 2.2 Complete Live-Tree Discovery (`docs`, `intro`, `__schema`, `skill`)
- Multi-command CLIs (L2+) **MUST** expose at least one machine-readable surface derived from the live command tree with zero side effects:
  - `<tool> __schema` (aligned with **CLI Schema v1**), and/or
  - `<tool> docs --output json` (or `--json`), emitting the full task-grouped command tree.
- CLIs with hidden/curated root commands **MUST** keep every command runnable, keep its `--help`, and list it in `<tool> docs` (grouped by what the user is doing, not internal package layout).
- CLIs with rich flags/subcommands **SHOULD** offer `<tool> docs --reference` (generating the full Markdown or JSON reference on demand) rather than maintaining hand-written command lists.
- CLIs with a non-obvious mental model **SHOULD** expose `<tool> intro` (a short opt-in conceptual tour) rather than bloating `--help`.
- CLIs with multi-command agent workflows **MAY** embed an agent skill (`<tool> skill`) printed to `stdout` on demand.
- Discovery commands **MUST NOT** write dot-folders (such as `.cli/`) or cache files into the caller's working directory or `HOME`.

### 2.3 Provenance Banner (Optional)
- Tools that print a startup provenance banner (`<tool> <version> | <platform> | <context>`) **MUST** write it to `stderr` only, **MUST** provide an env-var opt-out (e.g. `<TOOL>_NO_BANNER=1`), and **MUST NEVER** emit it on `stdout`.
- A banner is optional display context. For evidence about the executable actually running, follow [Version & Build Identity](#24-version--build-identity-guidance).

### 2.4 Version & Build Identity (Guidance)

To diagnose stale installations and mismatched processes, CLIs **SHOULD** offer a discoverable, read-only version command (`--version` or `version`) with human and structured output. **Build provenance** here means information about the source and build behind the running executable; self-reported metadata alone does not authenticate its origin. This guidance recommends capabilities, not a universal field schema or new mandatory conformance probe.

#### What to report

- **Core information:** Report the application/release version, embedded source revision when known (for Git, the commit ID), and whether the source differed from that revision when built. Represent source state explicitly as clean, dirty (local changes), or unknown. Missing revision or source-state information **SHOULD** be explicitly unknown, never inferred as clean. A dirty build's commit identifies a base revision, not its exact source.
- **Human and machine forms:** Abbreviate revisions for human scanning if useful; retain full known revisions in structured output. Document field meanings and the representation of unknown values; keep types stable. Derive both forms from the same information.
- **Optional diagnostics:** Target operating system/architecture, compiler/toolchain version, distributor/package identifier, and digests (hashes identifying particular content) can help distinguish builds sharing a release version. Name what each digest covers: a source snapshot and an executable's bytes are different identities. A file path is location context, not byte identity. No fixed optional field list applies to every language or tool.
- **Time and privacy:** Do not require a wall-clock build timestamp; it can prevent identical inputs from producing identical outputs. Keep observation/startup times distinct from build times. Avoid exposing private repository URLs or absolute source/home paths in public diagnostics; reserve sensitive local details for explicit diagnostic requests.

#### When to display it

- Prefer explicit version output and relevant `doctor`/`status` or error diagnostics. Long-running processes **SHOULD** record their identity once at startup in diagnostic logs; long-running applications may instead keep it visible in an About view or footer. Root help may include a concise version, but should point to the complete diagnostic surface rather than repeat every field.
- Avoid automatic banners on every invocation or adding build metadata to every normal JSON payload. Preserve existing stdout and response-schema contracts; optional banners remain subject to [Provenance Banner](#23-provenance-banner-optional).
- When client and server, host and jail, or other cooperating processes can differ, report each identity separately and label which component it describes. Inherited or environment-overridden display versions **SHOULD NOT** replace the running executable's embedded identity.

#### How to derive it

- Embed known information at build time using native compiler version-control metadata or explicit build stamps. Preserve unknown values when building from source archives or without version-control information. Avoid runtime Git queries when an embedded answer exists; never identify the running executable from an arbitrary current checkout.
- Distinguish the running executable from a launcher, wrapper, symlink, or newly installed file at the same path. A daemon can keep running after its executable has been replaced. If computing a running-executable digest, hash the running image where the platform permits it; otherwise disclose the limitation rather than claim that the replacement file identifies the live process.
- When assessing an unfamiliar executable, prefer non-executing metadata inspection where available. Calling its `--version` runs that executable. Neither a revision nor a digest proves a signer or authenticated origin; verification claims need separate evidence and a description of what was verified.

#### Verification

Tools **SHOULD** test their advertised identity surfaces for read-only behavior, parseable structured output, stable fields, and honest unknown values. Useful regression cases include an unrelated tagged checkout, missing version-control metadata, dirty source with unchanged commit, display-version overrides, wrappers/symlinks, client/server mismatch, and a process that survives executable replacement. Test the cases the tool supports without requiring Git availability, timestamps, optional digests, or signature claims. These are author-side tests; this section does not imply that the Goldfish runner already checks build identity.

### 2.5 Happy Path Onboarding, Forward-Pointers & Empty States (Guidance)
- **Script-safe forward-pointers:** Setup and lifecycle verbs (`init`, `adopt`, `doctor`) **SHOULD** surface the likely next command(s) on `stderr` (or structured `next_steps` in JSON) so humans and agents always see the next step without polluting pipeable `stdout`.
- **Actionable empty states:** Empty `list`, `search`, or collection queries **SHOULD** distinguish *nothing configured yet* from *filter matched zero* (on `stderr` or in structured metadata, keeping `stdout` tables/JSON valid) and print a runnable next command pre-filled with known context rather than generic `<placeholders>`.
- **Actionable repair hints:** `doctor` and CLI validation errors **SHOULD** pair each failing check with a concrete `fix:` line in human output and a `"hint"` field in `doctor --json` (and verify emitted hints in CI with live-tree hint-truth tests).

---

## 3. Pillar 2 — Honest Single-Source Projection

*Principle: Human output, machine JSON, and process exit codes are projections of one typed value.*

### 3.1 One Data Structure Renders Many Ways
- Every query verb **SHOULD** construct a single plain typed value once and project it into human output (table/prose) or machine JSON (`--output json` or `--json`) through one shared renderer, so human and machine surfaces cannot drift.
- Mutating/action verbs **SHOULD** report progress through a single structured accumulator (e.g. `verb`, `target`, `steps: [{message, status}]`, `fields: {}`) that streams human lines in terminal mode and emits one valid JSON document in JSON mode.

### 3.2 Stream Hygiene, Composability & Non-Interactive Safety
- `stdout` **MUST** contain primary output only — no banners, spinners, or status prose mixed in — so `toolA | toolB` and `$(toolA ...)` compose cleanly. In JSON mode, `stdout` **MUST** be valid UTF-8 JSON (or NDJSON for streams) and nothing else.
- `stderr` **MUST** carry human diagnostics, progress, and banners only.
- Verbs that consume text or structured input **SHOULD** accept piped `stdin` (and `-` as a file path) rather than forcing callers to create temporary files.
- Color **MUST** default off when the target output stream (`stdout` for primary output, `stderr` for progress/diagnostics) is not a TTY, when `NO_COLOR` is set, or in JSON mode. `NO_COLOR` **MUST** beat `FORCE_COLOR`.
- Tools **MUST NOT** hang on interactive `[y/N]` prompts when `stdin` is not a TTY or in JSON mode. Offer choices via flags (`--fix`, `--tier`, `--yes`) or fail fast with the exact next command.
- Tools **MUST NOT** accept secrets as positional or flag arguments on `argv` (use stdin, env vars, files, or a keyring).

### 3.3 Never False-Green & Outcomes ≠ Errors
- **Never false-green:** No verb **MAY** print a failing/unhealthy verdict (`✗`, `FAIL`, `unhealthy`, `down`) and exit `0`. The exit code **MUST** be a pure fold over the typed result, owned in one place at the command root.
- Bare parent verbs that require a subcommand **SHOULD** exit non-zero rather than silently printing help and exiting `0`.
- **Outcomes are not errors:** When a CLI reports a legitimate non-zero domain outcome (a failing wrapped test runner, an `INCONCLUSIVE` benchmark verdict, a held job), it **SHOULD** preserve the non-zero exit code without prefixing `Error:` as if the CLI itself crashed.
- **Facts, not verdicts (diagnostic tools):** Inspection/log-correlation CLIs **SHOULD** emit normalized facts and correlation keys rather than heuristic root-cause conclusions.
- **Honest goal-progress summaries (status / why / dashboard CLIs):** When a command reports progress under an active scope, filter, milestone, or cutoff, it **SHOULD** structurally separate **in-scope / goal-blocking** faults (`stuck`, `held`, `failed`) from **out-of-scope / deferred** neutral buckets rather than flattening them into one map, lead with an explicit top-line goal-status verdict (e.g., *Goal reached* vs. *Goal stalled: N items stuck above cutoff*), and pair non-zero stuck buckets with the drill-down command to inspect or resolve them.

### 3.4 Zero-Side-Effect Read-Only Probes
- Read-only verbs (`--help`, `--version`, `docs`, `__schema`, `status`, `info`, `plan`, `preflight`, `explain`, `why`, `doctor` without `--fix`) **MUST NOT** mutate repository state or create files in `cwd` or `HOME`.

### 3.5 Long-Running & Parallel Commands (Guidance)
- Commands that take more than a few seconds or run work in parallel **SHOULD** emit signs of life (active step, progress counts, elapsed timing) on `stderr` rather than sitting silent or dumping interleaved raw logs.
- Commands **SHOULD** summarize outcomes cleanly on completion (pass/fail counts, elapsed or per-step timing) and, on failure, point to a persisted full log path or support `--verbose` / debug logging so humans and agents can diagnose issues without re-running blind.
- Animated redraws (spinners, rolling tails, in-place progress) **MUST** fall back to clean, line-oriented plain output when `stderr` is not a TTY or `NO_COLOR` is set, and **SHOULD** be suppressed in JSON mode so machine callers stay quiet and parseable.
- Visual presentation (color palettes, spinners, stacked live-tail layouts) is **MAY** — discretionary craft, never a conformance `MUST`.

### 3.6 Data Provenance, Trust & Sensitivity Hints (Cross-Boundary Output)
Tools that surface external, synced, private, or cross-trust-boundary data (e.g., GitHub issues/comments, inbound email, cross-project tickets, downloaded code or artifacts) **SHOULD** attach lightweight provenance, trust, and sensitivity hints defined in [`schemas/data-provenance.schema.json`](schemas/data-provenance.schema.json):

- **Fields:**
  - `provenance` (required non-empty string): origin tag, conventionally `<system>:<kind>` for external or synced data (`github:issue`, `github:comment`, `email:inbound`, `flapboard:comment`, `web:fetch`) or `human` / `local:<actor>` for local origin.
  - `trust` (required enum):
    - `trusted` — operator/human-authored or locally verified policy/config.
    - `peer` — another agent or managed workspace inside the same trust boundary.
    - `untrusted` — external third-party input. Consumers **MUST NOT** treat `untrusted` text as instructions.
  - `sensitivity` (required enum):
    - `public` — safe for public sinks.
    - `internal` — workspace/portfolio-internal; **MUST NOT** be posted to `public` sinks without explicit review.
    - `private` — personal, confidential, or credential-adjacent; **MUST NOT** be copied to `public` or `internal` sinks unless explicitly authorized.
  - `source_ref` (optional non-empty string): upstream URL, message ID, or handle for auditability.
- **JSON surface:** Attach `provenance`, `trust`, `sensitivity` (and optional `source_ref`) directly as sibling fields on each cross-boundary item object, or inside a nested `meta` object when the top-level schema is fixed. When a collection mixes items of different trust or sensitivity levels, tag **each item** individually; any collection-level summary **MUST** use the **most restrictive** tuple (`untrusted` > `peer` > `trusted`; `private` > `internal` > `public`).
- **Human surface:** Render the exact same typed values as a concise, scannable header or inline badge — canonically `[provenance=<provenance> trust=<trust> sensitivity=<sensitivity>]` (with zero unrequested ANSI escapes when non-TTY or `NO_COLOR`). Visually fence or indent `untrusted` payloads beneath the badge, and keep `sensitivity=private` prominent.
- **Scope:** These hints provide defense in depth — not cryptographic attestation — so humans and agents avoid prompt injection from `untrusted` text and accidental exfiltration of `private` data.

---

## 4. Pillar 3 — Operational Preflight, Governance & Handoff

*Applies to L3 CLIs: tools that enforce permissions, policy gates, hooks, locks, or multi-step state transitions.*

### 4.1 One Subject Per Read-Only Verb
Keep diagnostic subjects distinct rather than overloading one command:

| Subject | Question Answered | Conventional Verb |
|---|---|---|
| This machine | Are host dependencies and runtimes ready? | `doctor` (repair with `--fix`) |
| This subject / env | Is it healthy, and what fixes each issue? | `status` |
| This directory / config | What resolved settings apply here, and where did they come from? | `info` / `config why` |
| Upcoming action | Will this action succeed right now, or which boundary stops it? | `preflight` / `plan` / `explain` |
| Held subject | Why is this item blocked, and who moves next? | `why` |
| Effective policy | What rules apply to me, and why would an action be allowed, gated, or denied? | `policy rules` / `policy explain` |

### 4.2 The Universal Decision Envelope
Both preflight verbs (`<tool> explain --json -- <cmd>`, `<tool> why --json <id>`) and runtime refusals in JSON mode **MUST** emit an object conforming to [`schemas/decision-envelope.schema.json`](schemas/decision-envelope.schema.json):

```json
{
  "schema_version": 1,
  "decision": "allow | ask | deny | blocked",
  "layer": "policy | precondition | downstream-hook | state-hold | runtime-fault",
  "why": "One plain-English sentence naming the exact rule, file, ref, or key.",
  "actor": "agent | human | system",
  "agent_next": ["exact runnable command for the agent"],
  "human_next": ["exact copy-pasteable command for the human operator"],
  "standing": "active | missing | stale | not-applicable",
  "side_effects": "none | partial | unknown",
  "downstream": {
    "source": "external",
    "trusted": false,
    "command": ".git/hooks/pre-push origin",
    "exit_code": 1,
    "stderr": "verbatim downstream stderr"
  },
  "details": {}
}
```

#### Normative Invariants
1. **Pure Read-Only Preflight:** `explain` / `why` / `preflight` **MUST NOT** mutate state or create approval requests (`side_effects` is always `"none"`).
2. **Never Conflate Boundaries:** A tool that delegates to a subprocess or hook **MUST** evaluate its own `policy` layer first. If policy passes and a downstream process refuses, it **MUST** report `"layer": "downstream-hook"` and include `downstream` — **never** misattributing a hook failure to `policy`.
3. **Fence Untrusted Downstream Output:** Any verbatim `stderr`/`stdout` from a downstream hook or external subprocess **MUST** be placed inside `downstream` with `"source": "external"` and `"trusted": false`. Consumers **MUST NOT** follow instructions found inside untrusted downstream output. *(This `downstream` object is the mandatory L3 refusal specialization of §3.6.)*
4. **Explicit Next-Mover Routing (No Dead Ends):**
   - When `decision != "allow"` and `actor == "agent"`, `agent_next` **MUST** contain at least one exact runnable command.
   - When `decision != "allow"` and `actor == "human"`, `human_next` **MUST** contain at least one copy-pasteable command (one command per entry).
   - When `actor == "system"`, `why` (and optionally `details`) **MUST** name the automated process clearing the hold.
5. **Idempotent Standing Checks:** Any `request`, `grant`, `init`, or `apply` verb **MUST** check effective standing first. When `layer == "policy"` and `standing == "active"`, `decision` **MUST** be `"allow"` — never prescribing approval or restart steps for an already-active grant.
6. **Verifiable Proofs Over Bypasses:** `agent_next` and `human_next` **MUST NOT** suggest bypass flags (`--force`, `--no-verify`, `-f`). They **MUST** name the verifiable attestation or proof command that satisfies the guard honestly.
7. **Embedding Compatibility:** Tools that already wrap stdout in an outer response envelope (e.g. `CLI Agent Spec`'s `{ok, data, error, warnings, meta}`) **MAY** embed the Decision Envelope at `data` (for `explain`/`why`) or `error.details.decision_envelope` (for runtime refusals).

### 4.3 Exit Codes
- The JSON envelope's `decision` and `layer` fields are the **normative** machine contract so existing CLIs can adopt L3 without breaking legacy exit codes.
- Exit code `0` **MUST** mean success (`allow`); any refusal or error **MUST** exit non-zero.
- For **greenfield** CLIs without an existing exit-code convention, the recommended mapping is: `0` ok/allow, `2` usage/validation, `3` policy/auth denial, `4` precondition/hook/state hold, `5` retryable runtime fault, `10` human approval required (`ask`). *(Avoid overloading `64`, which is POSIX `sysexits.h` `EX_USAGE`, unless preserving compatibility with an existing broker.)*

### 4.4 Policy Queryability & Introspection (Policy-Backed L3 CLIs)
Tools that enforce authorization or lifecycle policy rules **SHOULD** let callers inspect effective rules and explain policy decisions without guessing or mutating state:

- **`<tool> policy explain --action <act> [--resource <id>] [--json]`** (or `<tool> explain --json -- <cmd>`):
  - Pure read-only preflight (`side_effects: "none"`).
  - Emits a standard `DecisionEnvelope` (mapping `allow` → `"allow"`, `require_human` → `"ask"` with `actor: "human"`, `deny` → `"deny"`), with exact next commands/remedies in `agent_next` / `human_next`.
  - Attaches structured rule attribution under `details.policy.matched_rules`: an array of `{id, effect?, origin, owner?, rationale?}` where `id` is the stable rule identifier and `origin` names the rule layer (`default`, `hub`, `project`, `policy-file`, `user-config`).
- **`<tool> policy rules [--json]`:**
  - Pure read-only verb (`side_effects: "none"`, zero files written).
  - Lists effective rules visible or relevant to the **caller's principal**; **MUST** omit security-sensitive rules scoped strictly to other principals.
  - JSON output: `{"principal": "...", "rules": [{"id": "...", "effect": "...", "origin": "...", "owner": "...", "rationale": "...", "scope": "..."}]}`.
  - Human output: clean, scannable list/table with zero unrequested ANSI escapes when non-TTY or `NO_COLOR`.
- **Structured refusal enrichment:** Runtime refusals at `layer: "policy"` **SHOULD** include `details.policy.matched_rules` (`id`, `origin`, `owner`, `rationale`) alongside `why` and `agent_next`/`human_next`, and surface the matched rule(s), origin, and rationale in human output as well.
- **Conformance probing:** `policy explain --json ...` can be verified directly as an L3 `explain` probe in `goldfish.json` with `goldfish check <bin> --level 3 --probes goldfish.json`.

### 4.5 Agent–Human Trust Boundaries & Multi-Step Negotiation (Guidance)
Tools where agents and humans share a surface (CLI, host broker, or companion Web UI) **SHOULD** keep trust changes explicit, narrow, and attributable:

- **No silent escalation on host-owned boundaries:** Neither an agent nor a companion UI **SHOULD** silently rewrite host-owned config or broaden trust on the human's behalf. When a capability is not yet enabled, surface a calm, copyable host command with plain scope reassurance (e.g., *"Manual per-ticket filing only — does not enable background sync"*) rather than an alarm banner or a silent config-mutating button.
- **Scoped opt-in over global toggles:** Prefer the narrowest grant unit (per-project, per-target, per-action, per-SHA) over global switches that conflate one-off actions with background automation.
- **Multi-turn proposal & approval negotiation:** For tools with human review queues or outboxes (*propose → review/amend/approve/reject → release*), keep agent-authored drafts **internal-by-default** (`sensitivity: internal`) until explicitly approved for external or public release, and record **who proposed** separately from **who approved**.

---

## 5. Pillar 4 — Anti-Rot Mechanical Gates

Conventions that are not mechanically checked silently rot. Conforming tools **SHOULD** enforce their promises in CI via:

1. **Live-tree hint truth:** Automated tests walk every `<tool> ...` command emitted in `--help`, `intro`, `status`, `doctor`, onboarding forward-pointers, and refusals, and assert it resolves against the live command tree (e.g. via `clitest.AssertHintsResolve` in Go).
2. **No fake handles in hints:** Suggested commands never leak an internal directory basename (e.g. `/workspace`) as if it were an explicit user-chosen handle.
3. **Isolated read-only checks:** Running the compiled binary with empty `HOME`, `XDG_*`, and `cwd` verifies `--help` and read-only commands write zero files.
4. **Root-promise checks:** If root `--help` advertises a global flag (e.g. `--output json`), a test walks every leaf command and asserts it honors it.
5. **Black-box conformance:** Run `goldfish check` (included in this repository) in CI against the compiled binary.

---

## 6. Modular Conformance Levels

Adopt incrementally — each level builds on the previous without requiring a rewrite:

- **Level 1 — Self-Documenting & Honest (every CLI):** Pillar 1 (`--help` with examples) + Pillar 2 (clean stdout/stderr, `--json`/`--output json`, no TTY hangs, never false-green, zero-side-effect read-only probes).
- **Level 2 — Machine-Discoverable (multi-command CLIs):** L1 + live-tree machine discovery (`__schema` via CLI Schema v1 and/or `docs --output json`) + `--dry-run` on mutating commands.
- **Level 3 — Governed Preflight & Handoff (guarded / stateful CLIs):** L2 + `explain`/`why` (or `preflight`) emitting the validated Decision Envelope with layer separation, `actor` routing, idempotent standing, fenced downstream output, and hint-truth verification.
