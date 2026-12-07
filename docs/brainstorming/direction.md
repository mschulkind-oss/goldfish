---
status: draft
stage: DESIGN
next: Settle the name and exit-code stance, then promote Direction #6 into a v0.2 specification + black-box conformance runner.
---

# Direction Brainstorming: What Should This Spec Actually Be?

This catalog evaluates six concrete directions for this repository, grounded in both the external 2026 landscape ([`docs/research/agent-cli-landscape.md`](../research/agent-cli-landscape.md)) and an audit of production Go/Python developer CLIs (including `yolo-jail` and `tillr`).

---

## Governing Constraint (The Adoption Budget)

Every direction below is costed against the constraint that determines whether a CLI standard gets adopted or ignored:

> **An author of an existing Go, Python, Rust, or TypeScript CLI must be able to adopt the core contract in `<150 LOC` and `<1 hour`, without changing their flag parser, breaking existing exit codes, or taking on a runtime framework — and CI must be able to verify conformance black-box.**

Why this constraint is load-bearing: `CLI Agent Spec` already occupies the 167-requirement "build a framework" slot, and `Machine Mode` occupies the streaming-protocol slot. Anything heavier than `<150 LOC` to retrofit into `yolo`, `tillr`, or a standalone wrapper script will not get adopted even in everyday developer tooling.

---

## Overview

| ID | Direction | Adoption Cost (per CLI) | Unoccupied Niche? | Mechanically Checkable? | Verdict |
|---:|---|---|---|:---:|---|
| **#1** | Standalone Full-Stack CLI Protocol (seed "AOCP" v0.1) | ~400–800 LOC (re-specifies L1/L2 + exit codes) | Partial (L3 only) | Yes | **Displaced by #6** |
| **#2** | Preflight & Handoff Contract Only (L3-only extension) | ~80–150 LOC (`explain`/`why` + Decision Envelope) | Yes, but misses self-doc & projection | Yes | **Absorbed into #6** |
| **#3** | Docs & Skill Kit Only (`SKILL.md` + Checklist) | ~0 LOC (prose guidance) | Partial | **No** (drifts silently) | **Fold into #6** |
| **#4** | Universal Proxy / Wrapper Binary (`cli-guard`) | 0 LOC in target, high maintenance in proxy | No | Partial | **Rejected** |
| **#5** | Empirical Agent-Operability Benchmark Harness | N/A (eval harness, not a contract) | Partial | Expensive / noisy | **Deferred (post-v0.1)** |
| **#6** | **Four-Pillar Self-Documenting & Governed CLI Standard** | **Modular: ~100 LOC/pillar** (adopt Pillar 1–2 first, add 3–4 as needed) | **Yes (unifies proven Go/Python CLI patterns)** | **Yes** (black-box checker + live-tree gates) | **Recommended Pick** |

---

## Detailed Entries

### #1 — Standalone Full-Stack CLI Protocol (Seed "AOCP" v0.1)

**Hook:** Ship the original three-layer protocol (Discovery + Preflight + Execution/Exit Codes) as a self-contained rival to `CLI Agent Spec` and `aclig.dev`.

**The turn:** None — that is the problem. Layers 1 and 2 duplicate standards that already exist and have real tooling (`CLI Schema v1`, `aclig.dev`, `CLI Agent Spec`).

**Moving parts:**

| Component | What it does | What it fights |
|---|---|---|
| L1 `--help` + exit codes (`0,2,3,4,5,64`) | Re-specifies basic CLI hygiene and a custom exit-code table | Collides with `sysexits.h` (`64 = EX_USAGE`), `CLI Agent Spec` (`0–14`), and `ACLI` (`0–9`) |
| L2 `__schema` + `--dry-run` | Wraps CLI Schema v1 | Fine, but unnecessary to re-specify |
| L3 `explain`/`why` + 6-field Decision Envelope | Layered preflight, next-mover routing, standing, proofs | The genuinely valuable part — buried under L1/L2 noise |

**Why it fails the structural requirement:** Asking an existing CLI to change its exit-code table (especially overloading `64`) and conform to a custom L1/L2 profile blows the `<150 LOC` non-breaking adoption budget.

**Failure handling:** Tools cherry-pick L3 and ignore L1/L2, making "AOCP-compliant" meaningless.

> [!IMPORTANT]
> **Guardrail:** Never ship a spec whose name (`AOCP` — Agent-Operable CLI Protocol) collides with an existing org (`github.com/agentoperable` / `AOI-CLI`) while re-specifying 80% of what `aclig.dev` and `CLI Agent Spec` already own.

**Cost:**

| Budget Dimension | Estimate | Fit |
|---|---|---|
| Author retrofit LOC | 400–800 LOC | Fails (`>150 LOC`) |
| Breaking changes to existing CLIs | High (exit codes) | Fails |
| Spec surface to maintain | Large (3 layers) | Poor |
| **Verdict** | **Displaced by #2** | — |

> [!NOTE]
> **Displacement:** Strictly displaced by **#2**, which keeps 100% of the valuable L3 operational contract and drops the redundant L1/L2 reinvention.

---

### #2 — Preflight & Handoff Contract Only *(Absorbed into #6)*

**Hook:** Own only the operational governance layer (`explain`/`why`, 6-field Decision Envelope, layer separation, next-mover routing, idempotent standing, proofs-over-bypasses, downstream stderr fencing) and leave self-documentation and output projection to external specs.

**The turn:** Ruthlessly minimal scope — zero overlap with `aclig.dev` or `CLI Agent Spec`.

**Why it is too narrow:** Auditing production Go and Python developer CLIs revealed that **self-documentation** (curated door `--help`, `intro`, `docs --output json`, generated `--reference`, embedded skills), **honest single-source projection** (one typed struct → table + JSON + exit code; `actionResult`; outcomes ≠ errors; never false-green), and **anti-rot live-tree test gates** are *just as foundational* — and external specs don't capture those patterns either (e.g., none of them distinguish curated front-door `--help` from `docs`, or `actionResult` streaming/JSON duality, or outcomes ≠ errors, or live-tree hint-truth tests).

> [!NOTE]
> **Displacement:** Absorbed into **#6** as **Pillar 3** (Operational Preflight, Governance & Handoff). Every artifact designed for #2 (`decision-envelope.schema.json`, probe-based black-box checking) carries forward unchanged inside #6.

---

### #3 — Docs & Skill Kit Only (`SKILL.md` + Checklist)

**Hook:** Skip schemas and tooling; ship only `matt-craft/skills/agent-cli-design/SKILL.md` as a companion to `happy-path-principle`.

**The turn:** Zero code to maintain — pure prompt/review leverage.

**Moving parts:**

| Component | What it does | What it counters |
|---|---|---|
| `SKILL.md` | Checklist for CLI authors and reviewers | Ad-hoc refusal prose |

**Why it fails the structural requirement:** *Mechanism with no mechanism.* Without a JSON Schema and a black-box checker, every tool invents slightly different field names (just as Machine Mode's 16-CLI survey found 9 spellings of `type`), and hinted commands silently rot.

**Cost:** ~0 LOC per CLI, zero enforcement. **Verdict: Fold into #2** — ship the skill *backed* by the schema and checker.

---

### #4 — Universal Proxy / Wrapper Binary (`cli-guard`)

**Hook:** Build a wrapper binary that sits in front of arbitrary CLIs (`git`, `gh`, `kubectl`), scrapes their stderr, and synthesizes `explain --json` and Decision Envelopes externally.

**The turn:** Zero changes required in upstream CLIs.

**Moving parts:**

| Component | What it does | What it fights |
|---|---|---|
| Wrapper binary + regex rules | Parses upstream stderr and maps to `layer`/`actor` | Breaks whenever upstream phrasing changes; cannot inspect internal policy or standing state |

**Why it fails the structural requirement:** Directly violates `aclig.dev`'s core antipattern (*"Safety in the wrapper, not the binary"*). An agent with shell access can call the underlying binary directly, and an external wrapper cannot know whether a grant is already active (`standing`) or whether a broker policy passed before a hook failed.

**Verdict: Rejected.**

---

### #5 — Empirical Agent-Operability Benchmark Harness

**Hook:** Run real LLM agents against a suite of CLIs (with and without Decision Envelopes) and score single-shot success rate and wasted-repair turns.

**The turn:** Measures actual agent outcomes rather than static schema compliance.

**Why it's not the primary artifact:** Running live LLMs is slow, expensive, and non-deterministic — unsuitable as a per-commit CI gate. However, it is a great *follow-on* experiment once 2–3 real tools (`yolo`, `tillr`, and a git/publishing CLI) implement #2, to verify that layered preflight actually reduces wasted turns.

**Verdict: Deferred (post-v0.1 validation).**

---

### #6 — Four-Pillar Self-Documenting & Governed CLI Standard *(Recommended Pick)*

**Hook:** Standardize the exact four-pillar architecture already proven across real Go and Python developer CLIs — **Live-Tree Self-Documentation**, **Honest Single-Source Projection**, **Operational Preflight & Multi-Actor Handoff**, and **Anti-Rot Mechanical Gates** — structured into modular adoption levels so any CLI can adopt Pillar 1–2 in `<150 LOC` and add Pillar 3–4 as it gains boundaries or state.

**The turn:** Unlike #1 (which reinvented generic flag/exit-code tables), #6 **composes with `CLI Schema v1`** for `__schema` and keeps exit codes non-breaking, while standardizing the *distinctive* architectural patterns that neither `CLI Agent Spec`, `Machine Mode`, nor `aclig.dev` codify:
- Curated front-door `--help` + `intro` + `docs [topic]` (`--output json`) + generated `docs --reference` / `__schema` + embedded `skill` (*Information at the Point of Need*).
- One typed struct rendered as human table, `--output json`, and exit code; `actionResult` for streaming action verbs; never false-green; **outcomes ≠ errors**; zero-side-effect read-only probes.
- One subject per read-only verb (`doctor` vs `status` vs `info` vs `preflight`/`plan` vs `explain`/`why`) + the 6-field **Decision Envelope** (`decision`, `layer`, `why`, `actor`, `agent_next`, `human_next`, `standing`, fenced untrusted `downstream` stderr, `side_effects`) + proofs over bypasses.
- Mechanical anti-rot gates: live-tree hint truth tests, isolated empty `HOME`/`cwd` side-effect tests, root-promise tests, and a black-box conformance runner.

**Moving parts:**

| Component | What it does | What it serves / counters |
|---|---|---|
| Modular Specification (`SPEC.md`, 4 Pillars / 3 Conformance Levels) | Codifies Pillars 1–4 with RFC 2119 rules, referencing `CLI Schema v1` for `__schema` and keeping exit codes non-breaking | Gives both greenfield and retrofitted CLIs a crisp, non-bloated contract |
| `schemas/decision-envelope.schema.json` + `examples/` | Strict JSON Schema for preflight & runtime refusals (standalone or embedded) | One parser across tools; fences untrusted downstream stderr (`trusted: false`) |
| Black-box conformance runner (`check`) | Verifies `--help` / `docs --output json` / `__schema`, non-TTY stdout purity, isolated read-only zero-side-effect invariant, Decision Envelope probes, and **hint truth** | Turns conventions into an enforceable CI gate across Go, Python, Rust, TS |
| Companion `SKILL.md` (`agent-cli-design`) | Design/review checklist + CLI-vs-MCP rule, paired with `happy-path-principle` | Zero-coupling leverage during design and review |

**Why it fits the hard structural requirement:**
- **Modular adoption:** A simple CLI adopts Pillar 1 + Pillar 2 in `<150 LOC` (no forced `explain` if it has no policy gates). A guarded/stateful CLI adds Pillar 3 (Decision Envelope) in another `~100 LOC`.
- **Zero flag-parser lock-in & non-breaking exit codes:** Works identically across Go (`cobra`, `flag`), Python (`cyclopts`, `click`, `argparse`), Rust (`clap`), and TypeScript.
- **Proven in production:** Every single rule in Pillars 1–4 already has a working implementation in real shipped Go or Python CLIs.

**Failure handling:** Drift (a renamed verb in a hint, a leaf command ignoring `--output json`, a read-only probe writing into `HOME`, or a hook refusal misattributed to `policy`) fails CI immediately via the black-box checker or live-tree unit gate.

> [!IMPORTANT]
> **Guardrail:** Stay modular and stay in our lane. Delegate command-tree wire syntax to `CLI Schema v1`, delegate streaming event protocols to `Machine Mode`, and never mandate a global exit-code table that breaks existing tools.

**Cost:**

| Budget Dimension | Estimate | Fit |
|---|---|---|
| Author retrofit LOC (Pillar 1–2) | ~100–150 LOC | Fits |
| Author retrofit LOC (Pillar 3 Decision Envelope) | ~80–120 LOC | Fits |
| Breaking changes to existing CLIs | Zero | Fits |
| Conformance runner build cost | ~400–600 LOC (Go or Python) | Fits |
| **Verdict** | **Recommended pick — promote to design doc** | — |

> [!NOTE]
> **Displacement:** Displaces **#1**, absorbs **#2** as Pillar 3, and absorbs **#3** as its authoring skill.

---

## Standing Axioms

Every design decision in this repo is checked against these rules:

1. **Compose, don't duplicate.** Adopt `CLI Schema v1` for syntax discovery; cite `aclig.dev` / `CLI Agent Spec` for single-actor hygiene; own only the unoccupied operational governance layer.
2. **Safety and explainability live in the binary, not a wrapper or prompt.** Prose rules in a `SKILL.md` help design, but the contract must be enforceable black-box against the binary.
3. **Never conflate boundaries.** A tool that wraps or invokes a downstream process MUST evaluate its own policy first and attribute downstream failures to `downstream-hook` with fenced, verbatim diagnostics.
4. **Never trust downstream stderr.** Output from repository hooks or third-party subprocesses is untrusted external content (`trusted: false`) and MUST be structurally fenced so it cannot prompt-inject the caller.
5. **Every refusal names a real next mover.** `actor: "agent"` requires runnable `agent_next`; `actor: "human"` requires copy-pasteable `human_next`; `actor: "system"` names what clears the hold. No dead ends (per Happy Path Principle).
6. **Proofs over bypasses.** Refusals never suggest `--force` or `--no-verify`; they name the verifiable attestation or proof command.
7. **Idempotent standing.** Checking or requesting an already-active capability reports `standing: "active"` and `decision: "allow"` — never redundant setup instructions.

---

## Open Threads

Unresolved decisions to settle before promoting **#2** into a v0.2 specification:

1. **Naming (avoiding `agentoperable` / `AOI-CLI` collision):**
   - *Context:* `AOCP` (*Agent-Operable CLI Protocol*) is uncomfortably close to Machine Mode's `github.com/agentoperable` / `AOI-CLI`.
   - *Candidates:* **CLI Decision Contract (CDC)**, **Agent Preflight Protocol (APP)**, **CLI Handoff Spec (CHS)**, or **Operational CLI Contract (OCC)** (or keep `AOCP` if we don't care about the similarity).
   - *Leaning:* Pick a name anchored on what it actually does (**Decision / Preflight / Handoff**) rather than generic "Agent-Operable CLI."
2. **Exit-code stance:**
   - *Context:* Seed draft used `64` for `ask` (human approval), matching `yolo-jail`'s `gh` broker, which collides with POSIX `sysexits.h` `EX_USAGE`.
   - *Leaning:* Make `decision` + `layer` in the JSON envelope normative; only require `0` for `allow`/success and non-zero for refusal/error, with a *recommended* exit-code profile for greenfield CLIs (and explicitly note `yolo-jail`'s `64` as a legacy/profile exception).
3. **Embedding inside outer envelopes:**
   - *Context:* A tool already speaking `CLI Agent Spec`'s `ResponseEnvelope` (`{ok, data, error, warnings, meta}`) shouldn't have to break its top-level JSON shape to adopt our Decision Envelope.
   - *Leaning:* Support both standalone Decision Envelope output *and* embedding under `error.details.decision_envelope` (or `data` for `explain --json`) with a documented detection rule in the conformance checker.
4. **Preflight verb naming (`explain` vs `why` vs `--explain`):**
   - *Context:* Action-oriented preflight (`<tool> explain --json -- <cmd>`) vs state-oriented inspection (`<tool> why --json <id>`) vs flag-based (`<tool> <cmd> --explain --json`, as in Thomas Klok Rohde's manifest).
   - *Leaning:* Allow either subcommand (`explain` / `why`) or flag (`--explain`), declared in the conformance probe file (or CLI Schema `x-` metadata) so existing CLIs fit naturally.

---

## Recommendation

**Pick #6 (Four-Pillar Self-Documenting & Governed CLI Standard)**, which unifies the live-tree self-documentation and honest projection patterns proven in production Go/Python CLIs with the multi-boundary Decision Envelope from #2 and the authoring skill from #3. Next step: validate the Decision Envelope schema against real examples, settle naming & exit-code stance, then draft the modular v0.2 specification and build the black-box conformance runner.
