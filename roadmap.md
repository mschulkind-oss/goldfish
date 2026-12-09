# Roadmap

**Reconciled:** 2026-12-08

## Settled Rulings

- **OQ-1 (Public name):** **Goldfish** — repository `mschulkind-oss/goldfish`, Go module `github.com/mschulkind-oss/goldfish`, binary `goldfish`, skill `skills/goldfish/SKILL.md`, probe file `goldfish.json`.
- **OQ-2 (YOLO pack delivery):** `pack.toml` shipping `[[skills]]`, `[[briefing]]`, and `[[program]]` (`bin = "goldfish"`, `via = "pack"`, `from = "."`, `go build -trimpath -o bin/goldfish ./cmd/goldfish`, `run = "bin/goldfish"`).
- **OQ-3 (Static site):** Deferred until after first public push; will ship as a follow-up (separate `goldfish-site` repo or GitHub Pages).

## v0.1: First Public Release & Agent Adoption (Current)

- [x] Normative spec (`SPEC.md`), Decision Envelope JSON Schema, and validated examples.
- [x] Zero-dependency Go packages (`pkg/decision`, `pkg/clitest`) and `goldfish` L1–L3 conformance runner (`check`, `init`, `explain`, `docs`, `version`, `__schema`).
- [x] Agent distribution surfaces: YOLO pack (`pack.toml` building `bin/goldfish`), Claude plugin (`.claude-plugin/plugin.json`), `skills/goldfish/SKILL.md`, and `llms.txt`.
- [ ] Publish `mschulkind-oss/goldfish` and tag `v0.1.0`.

## v0.2: Dogfooding & Spec Hardening

1. Run `goldfish check` (L1–L3) against live Go and Python CLIs (starting with `yolo-jail` and `tillr`) to catch false positives or missing invariants before freezing v1.0.
2. Add optional `--output json` probe support to L1/L2 checks in `internal/check/`.

## v0.3: Static Site & Benchmarks

3. Build the human-facing `goldfish-site` static webpage publishing the spec, interactive before/after examples, schema, and `/llms.txt`.
4. Evaluate an empirical LLM agent-operability benchmark after 2–3 real repositories run `goldfish` in CI.
