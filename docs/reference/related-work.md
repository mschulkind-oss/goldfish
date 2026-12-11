# Related Work & Design Inspiration

A living index of external specifications, formal-methods patterns, and systems that inform Goldfish's design — especially for policy-backed, stateful, and cross-trust-boundary CLIs.

---

## 1. Policy Authorization & Formal Verification

- **AWS Cedar (`cedar-go` + Lean 4 Verification-Guided Development):**
  - Formal executable Lean 4 model of authorization semantics (*forbid trumps permit*), verified properties, and differential fuzzing against production Go/Rust runtimes.
  - **Why it matters for Goldfish:** Policy-backed L3 CLIs (`<tool> policy explain`, `<tool> policy rules`) work best when authorization decisions are deterministic, side-effect-free, and attributable to explicit rules (`id`, `origin`, `rationale`).
- **`statemap` + Go Fuzzing (`testing.F`):**
  - Declarative `.sm` state-machine specifications, structural invariant verification, generated typed Go transition routers, and fuzz testing across state transitions.
  - **Why it matters for Goldfish:** Guarded lifecycle CLIs can pair machine-verified state machines with Goldfish's `DecisionEnvelope` (`state-hold` / `precondition`) and `policy explain` so callers always know which transition is valid next.

## 2. Data Provenance & Prompt-Injection Defense

- **CaMeL (Google DeepMind, 2025 — *"Defeating Prompt Injections by Design"*):**
  - Separates control flow from untrusted data using explicit data provenance and capability tracking across trust boundaries.
  - **Why it matters for Goldfish:** Directly informs Goldfish [§3.6 Data Provenance, Trust & Sensitivity Hints](../../SPEC.md#36-data-provenance-trust--sensitivity-hints-cross-boundary-output) (`provenance`, `trust`, `sensitivity`, `pkg/provenance`) and [§4.2 Fence Untrusted Downstream Output](../../SPEC.md#normative-invariants) (`downstream.trusted = false`).

## 3. CLI Discovery, Machine Output & Failure UX

- **[CLI Schema v1](https://cli-schema.github.io/cli-schema/spec/v1/):** Adopted directly for L2 `<tool> __schema` command-tree discovery (`schemas/cli-schema-v1.schema.json`, `pkg/schema`).
- **[Machine Mode (`AOI-CLI`)](https://www.machinemode.io/spec):** Referenced for unbounded NDJSON streaming output when commands emit continuous event streams.
- **[CLI Agent Spec](https://cli-agent-spec.github.io/) & [`aclig.dev`](https://aclig.dev/invariants/):** Referenced for single-actor execution hygiene, bounded output, and untrusted stderr fencing (`_trusted: false`).
- **[Happy Path Principle](https://github.com/mschulkind-oss/yolo-jail/blob/main/docs/reference/happy-path-principle.md):** Direct UX companion for failure prose and next-step ladders; Goldfish's `DecisionEnvelope` is its structured wire representation.

See [`docs/research/agent-cli-landscape.md`](../research/agent-cli-landscape.md) for the full 2026 comparative landscape and empirical failure studies.
