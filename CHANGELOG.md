# Changelog

All notable changes to Goldfish are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-12-12

Goldfish ships its initial public specification, zero-dependency Go packages, black-box conformance runner, and agent pack so both humans and coding agents can pick up any CLI cold on `PATH`.

### Added

- **Normative Four-Pillar Specification:** [SPEC.md](SPEC.md) defines Level 1 through Level 3 conformance across progressive self-documentation, single-source JSON and human projection, operational preflight (`DecisionEnvelope`), policy queryability (`policy explain` and `policy rules`), cross-boundary data provenance hints (`provenance`, `trust`, `sensitivity`), and anti-rot mechanical gates.
- **Black-Box Conformance Runner (`goldfish`):** The `goldfish` CLI probes any binary on `PATH` for Level 1, Level 2 (`__schema` / `docs --output json`), Level 3 (`explain` / `why`), and optional [Good Citizen](GOOD-CITIZEN.md) behaviors without writing files into `HOME` or the working directory.
- **Zero-Dependency Go Packages:** `pkg/decision` validates and renders `DecisionEnvelope`, `PolicyTrace`, and `ActionResult`; `pkg/schema` builds and validates CLI Schema v1 documents; `pkg/provenance` formats and folds cross-boundary trust and sensitivity hints; `pkg/clitest` provides `testing.T` assertions for zero side effects, clean pipes, and hint resolution.
- **Agent Distribution Surfaces:** Includes [skills/goldfish/SKILL.md](skills/goldfish/SKILL.md), a two-line YOLO pack briefing, a Claude plugin manifest, and [llms.txt](llms.txt).
