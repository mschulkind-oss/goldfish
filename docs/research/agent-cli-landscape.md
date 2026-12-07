---
status: draft
stage: RESEARCH
next: Pick a concrete direction and name in docs/brainstorming/direction.md, then promote to a design doc.
---

# Agent-Operable CLI Landscape

> **Last verified:** 2026-12-06 (web survey of primary spec sites, published JSON schemas, and empirical failure studies).

This evergreen research document maps the 2026 ecosystem of specifications, guidelines, and empirical studies for command-line tools operated by AI agents. Its goal is to separate what is already solved — and should be adopted or composed — from what remains genuinely unsolved.

---

## 1. Executive Summary & Verdicts

Two layers of the agent-CLI problem are **already crowded and well-worked** as of late 2026:

1. **Static syntax & discovery** (command trees, flags, types, sidecar schemas) is cleanly addressed by **CLI Schema v1** and **OpenCLI**.
2. **Single-actor execution hygiene** (clean stdout/stderr, `--json` envelopes or JSONL streams, retryability, bounded output, prompt-injection fencing, non-TTY safety) is heavily covered by **CLI Agent Spec** (167 requirements), **Agent CLI Guidelines (`aclig.dev`)**, and **Machine Mode (`AOI-CLI`)**.

What **none** of the published specs solve is **multi-boundary, multi-actor operational governance**:
- Separating *which gate* stopped an action (`policy` vs `precondition` vs `downstream-hook` vs `state-hold` vs `runtime-fault`) without swallowing downstream errors.
- Routing the **next mover** explicitly across `agent`, `human`, and `system` with runnable commands for the right actor.
- Checking **idempotent standing** so request/setup commands never send humans on approval or restart loops for capabilities that are already active.
- Prescribing **verifiable proofs/attestations** instead of `--force` or `--no-verify` bypasses.

| Area | Verdict |
|---|---|
| Command/flag discovery schema | **Adopt CLI Schema v1** (`__schema` + `<binary>.cli-schema.json` sidecar). Do not invent another flag schema. |
| Generic L1/L2 hygiene (streams, bounded output, no TTY hangs, injection fencing) | **Compose / cite `aclig.dev` and `CLI Agent Spec`.** Borrow `CLI Agent Spec`'s `_trusted: false` external-content fencing and `side_effects` reporting. |
| Streaming long-running output | **Defer to Machine Mode (`AOI-CLI`).** Out of scope for a preflight/decision contract. |
| Multi-boundary preflight (`explain`/`why`), next-mover routing, standing checks, proofs-over-bypasses | **Unoccupied — primary target for this repository.** |

---

## 2. Empirical Evidence: Why Agents Actually Fail on CLIs

Before comparing specs, ground the requirements in measured failure data.

### 2.1 Trajectory Study: *Failure as a Process* (UCL & Nanjing University, July 2026)

Source: [arXiv:2607.09510](https://www.alphaxiv.org/abs/2607.09510) and [LatentEval summary](https://latenteval.ai/research/how-coding-agents-fail-trajectories) *(read-in-docs, 2026-12-06)*.

Across **1,184 annotated failed CLI coding-agent runs**:
- The decisive error lands at a **median of step 7** of a median **27-step** run, while the first outwardly visible symptom arrives around **step 16**.
- **Epistemic errors** cause **57.9%** of failures. Acting on an **unverified assumption** is the single largest trigger (**30.7%**); combined with specification neglect (**14.9%**), those two account for **45.6%** of all decisive errors.
- **After a run becomes unrecoverable, 82% of agents keep executing**, and **repairing the wrong problem** wastes more execution than any other behavior.

**Implication for CLI design:** Agents rarely fail because they couldn't parse a flag name. They fail because they *assumed* an action was permitted or a precondition held (no read-only preflight), and when something broke, the error misled them into repairing the wrong layer or retrying an action only a human could unblock.

### 2.2 Machine Mode's 16-CLI Output Survey (July 2026)

Source: [Machine Mode — State of CLI machine output, 2026](https://www.machinemode.io/state-of-cli-output) *(verified-from-source via published survey table, 2026-12-06)*.

Probing 16 widely used CLIs (`cargo`, `terraform`, `ripgrep`, `git`, `docker`, `kubectl`, `gh`, `aws-cli`, `stripe-cli`, `ansible`, `eslint`, `trivy`, etc.) against four machine-output basics (NDJSON, record type field, format version, terminal event with explicit success boolean):
- **0 of 16** satisfy all four basics.
- 10 of 16 mark record types using **9 different field names** (`reason`, `type`, `event`, `$report_type`, `kind`, `metadataType`, etc.).
- Only **1 of 16** (`cargo`'s `build-finished`) emits a terminal event with an explicit success boolean.

**Implication:** Even mature developer CLIs with `--json` flags do not converge on a uniform contract on their own. Standards only stick when they are small enough to adopt and backed by a mechanical checker.

### 2.3 Multi-Boundary Operational Incidents (Observed, 2026-12-05)

Four real multi-turn failures observed across `yolo-jail`, `tillr`, and custom git/publishing wrapper scripts:

1. **Conflated layers (`yolo access --json -- git push`):** `yolo access` ran `git push --dry-run` to probe broker grants. The repo's `.git/hooks/pre-push` rejected the push on a patch-branch rewrite guard; `yolo access` swallowed the hook's stderr and reported a broker refusal. The agent wasted turns diagnosing permissions that were already granted.
2. **Non-idempotent prescription (`yolo request git ...`):** Requesting a grant already active in `scope_grants` printed host setup instructions (`yolo config apply` + restart) instead of reporting active standing.
3. **Un-attestable legitimate transition (patch-branch publisher):** The pre-push guard only recognized `same-tree` rewrite attestations and lander receipts, leaving no non-bypass path for a legitimate upstream release rebase (`v1.7.0` → `v1.8.0`).
4. **Opaque fault provenance (`tillr-drain why` & `pi-build-agent-dir`):** A leaked `read_only` git shim surfaced as `adapter-refused` without distinguishing a policy denial from a leaked environment shim. Conversely, `tillr-drain why`'s explicit `mover` field proved immediately useful for routing who acts next.

---

## 3. Prior Art Survey

### Wave A — Static Syntax & Discovery ("OpenAPI for CLIs")

| Spec / Tool | Mechanism | Strengths | Gaps / Verdict |
|---|---|---|---|
| **[CLI Schema v1](https://cli-schema.github.io/cli-schema/spec/v1/)** *(Draft, checked 2026-12-06)* | UTF-8 JSON emitted via `<tool> __schema` or sidecar `<binary>.cli-schema.json`. Root fields: `schemaVersion`, `name`, `version`, `globalOptions`, `commands`, `namespaces`, `requiresAuth`, `authCommands`, `reservedMetaCommands`, `x-` extensions. Ships `@cli-schema/spec` validator. | Cleanest minimal syntax schema; AOT-safe via sidecar (no process spawn needed in sandboxes); extensible via `x-`. | Syntax only — no preflight, refusals, or runtime state. **Verdict: Adopt for command discovery.** |
| **[OpenCLI](https://opencli.dev/specification)** *(v1.0.0-alpha.16, checked 2026-12-06)* | Declarative YAML/JSON document (`opencliVersion`, `info`, `binary`, `commands`, `args`, `flags`) for contract-first CLI codegen and docs. | Good for generating boilerplate, docs, and completions from a spec file. | Separate authored spec drifts from hand-written CLIs; no runtime decision contract. **Verdict: Reject as dependency; CLI Schema v1 is lighter.** |
| **[`openapi-cli-kit`](https://github.com/pkcpkc/openapi-cli-kit)** *(read-in-docs, 2026-12-05)* | Maps subcommands/flags/exit-codes directly onto OpenAPI 3.1 paths/params/responses. | Reuses OpenAPI tooling. | Awkward fit for non-CRUD CLIs and local state machines. **Verdict: Reject.** |
| **[Google Workspace CLI (`gws`)](https://github.com/googleworkspace/cli)** *(read-in-docs, 2026-12-06)* | Dynamically generates its CLI surface at runtime from Google Discovery Documents; ships `gws schema` and `CONTEXT.md` advising field masks for context-window protection. | Real-world validation of schema-driven discovery + context-bounded output. | API-wrapper specific; no multi-actor preflight. **Verdict: Reference exemplar for dynamic schema + field masks.** |

### Wave B — Agent-First Execution & Error Conventions

| Spec / Tool | Mechanism | Strengths | Gaps / Verdict |
|---|---|---|---|
| **[CLI Agent Spec](https://cli-agent-spec.github.io/)** *(v1.16, checked 2026-12-06)* | 76 failure modes, 167 requirements (L1: 12, L2: 51, L3: 167). Canonical JSON schemas: `ResponseEnvelope` v2.4 (`ok`, `data`, `error`, `warnings`, `meta`), 15 exit codes (`0–14`, reserving `64–78` for POSIX `sysexits`), `error.fix_command`, `error.retryable`/`retry_after_ms`, `side_effects` on exit codes, `_source: external` + `_trusted: false` for wrapped stderr, Python conformance runner (`conformance/run.py`), 10 skills. | Most thorough single-actor spec in existence. Excellent treatment of retries, partial side effects, and prompt-injection fencing of wrapped subprocess stderr. | Heavy (167 requirements); single-actor only (`fix_command` assumes the agent can run it; `PERMISSION_DENIED` just says "escalate or stop"); no preflight layer separation or standing checks. **Verdict: Do not compete with it; borrow `_trusted: false` fencing and `side_effects`, and make our Decision Envelope embeddable inside its `error` / `data`.** |
| **[Machine Mode (`AOI-CLI`)](https://www.machinemode.io/compare)** *(1.0-alpha, `github.com/agentoperable`, checked 2026-12-06)* | JSONL event stream (`aoi:meta`, typed domain events, `aoi:summary` with required `ok` boolean), `sysexits` (`64–78`) + `124/130/141`, offline `schema`/`capabilities`, `aoi-probe`/`aoi-lint`. | Best design for long-running, streaming, pipeline CLIs; backed by the 16-CLI empirical survey. | Streaming-centric; single-actor only. **Note:** org name `agentoperable` / `AOI-CLI` is dangerously close to the draft name `AOCP` (*Agent-Operable CLI Protocol*). **Verdict: Defer streaming to AOI-CLI; avoid name collision.** |
| **[Agent CLI Guidelines (`aclig.dev`)](https://aclig.dev/invariants/)** *(v0.4, `rnwolfe/agent-cli-guidelines`, checked 2026-12-06)* | 10 Core invariants (typed streams, read-only by default with mutations gated *in the binary*, structured output, distinct exit codes, non-interactive + no secrets on argv, self-describing `schema` + `agent` guide, structured errors, bounded output, untrusted content fencing, append-only surface). Five real adopters (`rivr`, `gfly`, `knit`, `vabc`, `nxstate`). | Crisp, pragmatic, and grounded in real shipped tools; explicitly tags every rule with the LLM capability assumption it rests on. | Single-actor model; no multi-boundary preflight or human/system handoff contract. **Verdict: Strong L1/L2 companion; adopt its "safety in the binary, not the wrapper" principle.** |
| **[ACLI](https://alpibrusl.github.io/acli/)** *(v0.1.0 Draft, checked 2026-12-06)* | Progressive discovery (`--help` with types/examples/`SEE ALSO`, `introspect`, `skill`, `.cli/` dir) and exit codes `0–9` (`3=NOT_FOUND`, `4=PERMISSION_DENIED`, `5=CONFLICT`, `8=PRECONDITION_FAILED`). | Clean `--help` conventions. | Writing `.cli/` into caller cwd pollutes repos; no conformance runner yet; exit codes conflict with both `CLI Agent Spec` and `sysexits`. **Verdict: Borrow `--help` conventions only.** |
| **[`x0c/agent-friendly-cli-skill`](https://github.com/x0c/agent-friendly-cli-skill)** *(read-in-docs, 2026-12-06)* | Skill + 51 pitfalls; advocates read-then-write optimistic locking via `--version` fingerprints (instead of `--yes`) and immutable plans for high-risk mutations. | Sharp safety pattern for mutating CLIs. | Single-actor; skill-only (no machine schema or conformance runner). **Verdict: Borrow immutable-plan / fingerprint idea where relevant.** |
| **[Happy Path Principle](https://github.com/mschulkind-oss/yolo-jail/blob/main/docs/reference/happy-path-principle.md)** *(coined 2026-10-01, verified local skill 2026-12-06)* | Human & agent failure UX: 4-rung next-step ladder (*do it* → *one command* → *exact platform instructions* → *name the owner*), dead-end test, tested hints, re-check after repair. | Directly solves dead-end errors and hint rot. | Prose-focused; no machine-readable wire schema. **Verdict: Direct UX companion — our Decision Envelope is its structured wire representation.** |

---

## 4. Capability Comparison Matrix

| Capability | CLI Schema v1 | CLI Agent Spec v1.16 | Machine Mode (AOI-CLI) | `aclig.dev` v0.4 | Happy Path Principle | **Unoccupied Gap** |
|---|:---:|:---:|:---:|:---:|:---:|:---:|
| Machine command/param schema | **Yes** (`__schema`) | **Yes** (`--schema` / manifest) | **Yes** (`schema`) | **Yes** (`schema`) | No | Adopt CLI Schema v1 |
| Clean stdout/stderr & non-TTY | No | **Yes** | **Yes** | **Yes** (I1, I5) | No | Solved |
| Structured errors + retryability | No | **Yes** (`ResponseEnvelope`) | **Yes** (`aoi:error`) | **Yes** (I7) | Prose | Solved (single-actor) |
| Untrusted content / stderr fencing | No | **Yes** (`_trusted: false`) | No | **Yes** (I9) | No | Borrow `_trusted: false` |
| Bounded output / pagination | No | **Yes** | Streaming | **Yes** (I8) | No | Solved |
| **Layered preflight (`explain`/`why`) separating policy vs hook vs state** | No | No | No | No | No | **Yes** |
| **Multi-actor next-mover routing (`agent \| human \| system`)** | No | No (`fix_command` is agent-only) | No | No | Prose only | **Yes** |
| **Idempotent standing checks (`active \| missing \| stale`)** | No | No | No | No | No | **Yes** |
| **Verifiable proofs over `--force`/`--no-verify` bypasses** | No | No | No | Partial (gates) | Partial | **Yes** |
| **One envelope shared by preflight AND runtime refusals** | No | No | No | No | No | **Yes** |

---

## 5. Exit Code Fragmentation Finding

Every spec in the wild picks a **different** exit-code table:
- **POSIX `sysexits.h`** (used by Machine Mode; reserved by CLI Agent Spec): `64` = `EX_USAGE`, `65–78` = data/system/perm errors.
- **CLI Agent Spec v1.16**: `0–14` (`2=ARG_ERROR`, `4=PRECONDITION`, `7=PERMISSION_DENIED`, `8=AUTH_REQUIRED`, `14=INCOMPLETE`).
- **ACLI v0.1.0**: `0–9` (`3=NOT_FOUND`, `4=PERMISSION_DENIED`, `5=CONFLICT`, `8=PRECONDITION_FAILED`).
- **Seed AOCP draft**: `2=usage`, `3=policy`, `4=precondition/hook/state`, `5=retryable`, `64=human approval` *(collides directly with `sysexits.h` `EX_USAGE`!)*.

**Verdict:** Mandating a brand-new global exit-code table creates an immediate adoption barrier for existing CLIs (`git`, `gh`, `yolo`, `tillr`, or any tool already following `sysexits` or `CLI Agent Spec`). The normative contract MUST live in the JSON envelope's `decision` and `layer` fields; exit codes should be documented as a **recommended profile** (with `0` = `allow` / success and non-zero = refusal/error), not a hard breaking requirement for existing tools.

---

## 6. CLI vs. MCP Boundary (2026 Consensus)

Cross-referencing 2026 production writeups ([BetterClaw](https://www.betterclaw.io/blog/agent-tools-mcp-vs-skills-vs-cli), [Firecrawl](https://www.firecrawl.dev/blog/mcp-vs-cli), `aclig.dev`):
- **CLI wins** for local tools, composable pipelines, zero startup context tax, and binaries already on `PATH`.
- **MCP wins** when you need OAuth-managed remote SaaS integrations for non-technical users, or a long-lived stateful runtime across calls (live browser tab, interactive debugger) that cannot cheaply re-attach via a local socket or state file.
- The 2026 pattern is **hybrid**: CLI for execution, Skills for workflow guidance, MCP only where stateful sessions or remote OAuth registries justify the overhead.

---

## 7. Fast-moving — verify before building

- **CLI Schema v1** (`cli-schema.github.io/cli-schema/spec/v1/`): still marked *Draft* as of 2026-12-06; re-verify `@cli-schema/spec` meta-schema version before vendoring it into a conformance checker.
- **CLI Agent Spec** (`cli-agent-spec.github.io`): at v1.16 (`ResponseEnvelope` 2.4, `ExitCode` 1.1) as of 2026-12-06; check `CHANGELOG.md` if adding an adapter/embedding mapping.
- **Machine Mode (`AOI-CLI`)** (`machinemode.io`): `1.0-alpha` as of 2026-10-23; `aoi-lint` was listed as in development.
- **Agent CLI Guidelines (`aclig.dev`)**: `v0.4 (draft)` as of 2026-12-06.

---

## 8. Sources

- [CLI Schema Specification v1](https://cli-schema.github.io/cli-schema/spec/v1/) — Primary spec for `__schema` and `<binary>.cli-schema.json` sidecar discovery.
- [CLI Agent Spec — Shared Schemas](https://cli-agent-spec.github.io/schemas/) — Canonical `ResponseEnvelope` v2.4 and `ExitCode` 1.1 JSON Schemas, including `_trusted: false` external-content fencing.
- [Machine Mode — CLI Standards Compared](https://www.machinemode.io/compare) — Side-by-side comparison of AOI-CLI, CLI Agent Spec, `clig.dev`, and 12 Factor CLI Apps.
- [Machine Mode — State of CLI Machine Output (2026)](https://www.machinemode.io/state-of-cli-output) — Empirical probe of 16 widely used CLIs showing 0/16 satisfy four machine-output basics.
- [Agent CLI Guidelines (`aclig.dev`) — Invariants](https://aclig.dev/invariants/) — 10 Core invariants for agent-driven CLIs with explicit LLM capability assumptions and real adopters.
- [OpenCLI Specification](https://opencli.dev/specification) — Contract-first YAML/JSON CLI specification (v1.0.0-alpha.16).
- [ACLI Specification](https://alpibrusl.github.io/acli/) — Progressive discovery (`--help`, `introspect`, `skill`) and exit code draft (v0.1.0).
- [`x0c/agent-friendly-cli-skill`](https://github.com/x0c/agent-friendly-cli-skill) — Optimistic locking (`--version` fingerprints), immutable plans, and 51 agent-CLI pitfalls.
- [Failure as a Process (arXiv:2607.09510)](https://www.alphaxiv.org/abs/2607.09510) & [LatentEval summary](https://latenteval.ai/research/how-coding-agents-fail-trajectories) — UCL/Nanjing study of 1,184 failed CLI coding-agent trajectories.
- [Google Workspace CLI (`gws`)](https://github.com/googleworkspace/cli) — Real-world schema-driven agent CLI using runtime Discovery Documents and field masks.
- [The Happy Path Principle](https://github.com/mschulkind-oss/yolo-jail/blob/main/docs/reference/happy-path-principle.md) — Next-step ladder, dead-end test, and tested-hint rules for failure UX.
