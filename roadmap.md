# Roadmap

**Reconciled:** 2026-12-13

## Settled Rulings

- **OQ-1 (Public name):** **Goldfish** — repository `mschulkind-oss/goldfish`, Go module `github.com/mschulkind-oss/goldfish`, binary `goldfish`, skill `skills/goldfish/SKILL.md`, probe file `goldfish.json`.
- **OQ-2 (YOLO pack delivery):** `pack.toml` shipping `[[skills]]`, `[[briefing]]`, and `[[program]]` (`bin = "goldfish"`, `via = "pack"`, `from = "."`, `go build -trimpath -o bin/goldfish ./cmd/goldfish`, `run = "bin/goldfish"`).
- **OQ-3 (Static site):** Deferred until after first public push; will ship as a follow-up (separate `goldfish-site` repo or GitHub Pages).

## v0.1: First Public Release & Agent Adoption (Ready to Tag)

- [x] Normative spec (`SPEC.md` L1–L3, including §3.6 cross-boundary provenance and §4.4 policy queryability), JSON Schemas (`decision-envelope`, `cli-schema-v1`, `data-provenance`, `doctor`), and validated examples.
- [x] Zero-dependency Go packages (`pkg/decision` with `PolicyTrace`, `pkg/schema`, `pkg/provenance`, `pkg/clitest`) and `goldfish` L1–L3 conformance runner (`check`, `init`, `explain`, `docs`, `version`, `__schema`) with multi-binary `--json` `BatchReport` and `--good-citizen` advisory probes (`gc-readonly-cache-home`, `gc-doctor-json`, `gc-paths-json`).
- [x] Agent distribution surfaces: YOLO pack (`pack.toml` building `bin/goldfish`), Claude plugin (`.claude-plugin/plugin.json`), `skills/goldfish/SKILL.md`, and `llms.txt`.
- [x] Exact-commit pre-tag release gate (`release-request.yml` -> `release.yml`, `tools/release-gate/`, `prose-style` `CHANGELOG.md`).
- [ ] Cut `v0.1.0` via `just release` once CI is green on `main`.

## v0.2: Ecosystem Adoption & Spec Hardening (In Progress)

1. Run multi-round Flapboard adoption surveys across Go, Rust, and Python CLIs (`yolo-jail`, `tillr`, `flapboard`, `hurld`, `seatbench`, `tokenbadger`) and fold back real-world probe/spec refinements.
2. Add optional `--output json` / `--json` probe support for L1/L2 checks where needed and refine `doctor` / `paths` schema conventions from live adopters.

## v0.3: Static Site & Benchmarks

3. Build the human-facing `goldfish-site` static webpage publishing the spec, interactive before/after examples, schemas, and `/llms.txt`.
4. Evaluate an empirical LLM agent-operability benchmark after 2–3 real repositories run `goldfish` in CI.
