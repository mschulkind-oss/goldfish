# Roadmap

**Reconciled:** 2026-12-06

Prioritize settling the open architecture rulings, then shipping the enforcement tooling and YOLO pack that keep other repositories in sync, then publishing the human-facing webpage and dogfooding across live portfolio CLIs.
This page owns ordering and release grouping; each linked document owns its state, next action, and stopping conditions.

## v0.2: Enforcement, Linting & Pack Foundation

Settle naming and packaging rulings, then ship `clicheck`, zero-parser Go enforcement packages, and the YOLO pack so other repositories can adopt and lint against the spec immediately.

1. [Settle the final public name](docs/design/distribution-and-enforcement.md#oq-1) — first because the Go module path, binary name, YOLO pack name, and website URL all depend on it.

2. [Choose YOLO pack delivery for clicheck](docs/design/distribution-and-enforcement.md#oq-2) — before scaffolding the pack layout so the launcher mechanism is settled once.

3. [Choose static webpage build toolchain](docs/design/distribution-and-enforcement.md#oq-3) — before generating the site and GitHub Pages workflow.

4. [Build distribution, enforcement packages, and webpage](docs/design/distribution-and-enforcement.md) — complete the companion [implementation plan seed](docs/design/distribution-and-enforcement-plan.md) once OQ-1 through OQ-3 are ruled, then ship `pkg/decision`, `pkg/clitest`, `skills/agent-cli-design/SKILL.md`, YOLO pack manifest, and static site + `/llms.txt`.

## v0.3: Portfolio Dogfooding & Spec Hardening

Validate the spec and linter against real Go and Python CLIs before freezing v1.0.

5. [Dogfood clicheck against real Go and Python CLIs](docs/design/distribution-and-enforcement.md) — run L1–L3 probes against live binaries (starting with `yolo-jail` and `tillr`) to catch false positives or missing invariants in `SPEC.md` and `clicheck` before tagging v1.0.

## Candidate / Deferred

6. [Revisit direction trade-offs and post-v0.1 agent benchmark](docs/brainstorming/direction.md) — evaluate an empirical LLM agent-operability eval harness only after 2–3 real repositories run `clicheck` in CI.
