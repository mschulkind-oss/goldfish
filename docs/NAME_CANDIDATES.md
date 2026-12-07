# Name Candidates: Agent-Operable CLI Specification & Conformance Runner

A working specification, JSON Schema, zero-parser Go enforcement helpers (`pkg/decision`, `pkg/clitest`), agent design skill, and black-box conformance runner for **self-documenting, honest, agent-and-human CLIs**.

## Discovery & Usage Lens

This project is not just a library or just a markdown spec — one name has to carry **five real surfaces**:

1. **Search & social discovery (GitHub, HN, Google, Reddit):** Developers search for *"agent cli spec"*, *"cli linter for agents"*, *"cli instead of mcp"*, or *"how to make a cli agent-friendly"*. A name that immediately signals **CLI + verification/linting/honesty** earns clicks even without a paragraph of explanation.
2. **Shell invocation (the primary daily verb):** People type `<name> check ./mycli --level 2` in local terminals and CI workflows. Ideal length is 6–9 lowercase ASCII characters, zero hyphens, no collision with coreutils or popular tools, easy to type fast.
3. **Conformance badge & PR review shorthand:** Maintainers will say *"Does this CLI pass `<name>` L2?"* or *"run `<name>` in CI."* Names that work naturally as both a **tool noun** and a **standard/bar** ("passes `clilint` L2", "meets `vericli` L2") spread much faster than abstract names.
4. **Go import path & YOLO pack / skill name:** `github.com/mschulkind-oss/<name>/pkg/decision` and `packs = ["mschulkind-oss/<name>"]`. Short, crisp, and obvious in `go.mod` and `AGENTS.md`.
5. **Spec URL & `/llms.txt` prompt pasting:** Developers paste `https://<name>.dev/llms.txt` (or `mschulkind-oss.github.io/<name>/llms.txt`) directly into coding-agent prompts. Must be unambiguous when spoken or typed from memory.

> **Availability check (2026-12-06):** Verified live against PyPI (`pypi.org/pypi/<name>/json`), npm (`registry.npmjs.org/<name>`), and GitHub user/org namespace (`github.com/<name>`). `mschulkind-oss/<name>` repo and Homebrew tap slots are all open (no repo exists yet). `—` = not applicable (Go project, no Rust crate).

## Top Tier

Short (7–8 chars), pronounceable, **100% free across PyPI, npm, and GitHub**, and strong across discovery, shell UX, and conformance shorthand.

| Name | Len | PyPI | npm | GitHub user | Go / Tap | Why this fits (discovery & usage) |
|---|---|:---:|:---:|:---:|:---:|---|
| **`clilint`** | 7 | Free | Free | Free | Free | **Best overall discovery + shell UX.** Instant mental model alongside `shellcheck`, `eslint`, `hadolint`, `golangci-lint`. Anyone seeing `clilint check ./mycli` or `brew install clilint` knows what it does in 0.5 seconds. Strong GitHub/Google search match for "cli linter". Slight trade-off: leans "linter" over "spec", so pair with tagline *"The spec & linter for agent-operable CLIs."* |
| **`vericli`** | 7 | Free | Free | Free | Free | **Best brandable spec + tool hybrid.** Pronounceable ("veri-CLI"), blends *verify* + *veritas* (honest projection / never false-green) + *CLI*. Reads naturally as a standard ("`vericli` L2 compliant"), a Go module (`vericli/pkg/decision`), a binary (`vericli check`), and a domain (`vericli.dev/llms.txt`). |
| **`cmdlint`** | 7 | Free | Free | Free | Free | Same instant-comprehension superpower as `clilint`, slightly broader ("command linter"). Very clean in shell (`cmdlint check ./tool`) and CI YAML. Slightly less SEO punch than `cli` for "agent CLI" searches. |
| **`clicert`** | 7 | Free | Free | Free | Free | **Strongest conformance-badge framing.** Literally says "CLI certification / conformance". Phrases like *"passes `clicert` L2"* and *"`clicert` badge"* read effortlessly in READMEs and PR reviews. |
| **`speccli`** | 7 | Free | Free | Free | Free | Leads with **specification** rather than linter — great if you want the normative `SPEC.md` + `/llms.txt` to be the flagship and the runner to be its companion. Clean `speccli check ./mycli`. |
| **`cligauge`** | 8 | Free | Free | Free | Free | Tactile craft metaphor (a machinist's gauge checks tolerances without redesigning the part — mirrors the zero-parser black-box runner). Memorable on HN; clearly about measuring CLIs. |
| **`clivouch`** | 8 | Free | Free | Free | Free | Directly echoes Pillar 2 & 3 (**honesty, verification, attestation** — "vouch for your CLI"). Distinctive, warm, and fits the `mschulkind-oss` craft-tool naming feel. |
| **`clitruth`** | 8 | Free | Free | Free | Free | Nails the thesis (*"honest single-source projection, never false-green, live-tree hint truth"*). Very sticky in blog posts and HN titles ("`clitruth`: stop shipping lying CLIs to agents"). |
| **`cliplumb`** | 8 | Free | Free | Free | Free | Plumb line = true, vertical, honest measurement. Fits `mschulkind-oss` tactile craft naming (`swarf`, `tillr`, `mavor`) while keeping `cli` right in front for discovery. |
| **`cmdcheck`** | 8 | Free | Free | Free | Free | Clean, self-explanatory sibling to `shellcheck` (since `clicheck` is taken on PyPI and GitHub). Immediately understood in CI logs and `Justfile`s. |

## Recommended

All **100% free across PyPI, npm, and GitHub** — slightly longer (8–10 chars), narrower angle, or slightly less punchy than Top Tier.

| Name | Len | PyPI | npm | GitHub user | Go / Tap | Why this fits (discovery & usage) |
|---|---|:---:|:---:|:---:|:---:|---|
| **`cligrade`** | 8 | Free | Free | Free | Free | Directly maps to L1 / L2 / L3 conformance grading (`cligrade ./mycli`). Clear, friendly, slightly school-report-card toned. |
| **`clishape`** | 8 | Free | Free | Free | Free | Evokes CLI surface design (curated front-door `--help`, verb taxonomy, output shape). Great for the spec + skill, slightly softer as a CI linter verb. |
| **`cliassay`** | 8 | Free | Free | Free | Free | "Assay" = test purity/composition before trusting it. Crisp craft metaphor; slightly less familiar word for non-native English speakers. |
| **`clikeel`** | 7 | Free | Free | Free | Free | Short, nautical/structural ("keeps your CLI upright and true"). Cool brand, though discovery relies more on the tagline. |
| **`cliseam`** | 7 | Free | Free | Free | Free | Highlights the agent/human/system boundary ("clean seam between agent and CLI"). Good for Pillar 3; less obvious as a general CLI linter. |
| **`clirule`** | 7 | Free | Free | Free | Free | Short and direct ("rules for CLIs"). Works well for both spec and linter, slightly generic. |
| **`cliform`** | 7 | Free | Free | Free | Free | Good form / conformance. Short and clean, though "form" can suggest web/TUI forms. |
| **`clifirm`** | 7 | Free | Free | Free | Free | Solid, reliable CLIs. Short and free everywhere, slightly ambiguous ("firm" = company vs sturdy). |
| **`clidoors`** | 8 | Free | Free | Free | Free | Direct nod to Pillar 1's curated front-door `--help`. Memorable, though narrows the identity to Pillar 1. |
| **`cliverify`** | 9 | Free | Free | Free | Free | Zero ambiguity in CI (`cliverify check ./bin`), just 2 chars longer than `vericli` / `clilint`. |
| **`clihonest`** | 9 | Free | Free | Free | Free | Captures the honesty thesis verbatim; slightly clunky syllable break (`cli-honest`). |
| **`honestcli`** | 9 | Free | Free | Free | Free | Reads much more naturally than `clihonest` ("build an `honestcli`", `honestcli.dev`). Great blog/manifesto energy; slightly long as a shell command. |
| **`plaincli`** | 8 | Free | Free | Free | Free | Appeals strongly to the "no MCP server, just a plain CLI" thesis. Clear and approachable; doesn't explicitly signal linting/conformance. |
| **`clearcli`** | 8 | Free | Free | Free | Free | Clean, readable, agent-and-human friendly. Slightly generic. |
| **`crispcli`** | 8 | Free | Free | Free | Free | Evokes tight `--help` and zero noise. Nice vibe, less discovery punch. |
| **`plumbcli`** | 8 | Free | Free | Free | Free | Inverted `cliplumb`. Reads well in English ("plumb CLI"). |
| **`vouchcli`** | 8 | Free | Free | Free | Free | Inverted `clivouch`. Good for attestation/verification framing. |
| **`assaycli`** | 8 | Free | Free | Free | Free | Inverted `cliassay`. |
| **`lintcli`** | 7 | Free | Free | Free | Free | Action-first twin of `clilint`. Works great as a shell command (`lintcli ./mycli`), slightly less natural as a spec name than `clilint`. |
| **`checkcli`** | 8 | Free | Free | Free | Free | Action-first twin of `cmdcheck`. Ultra-clear in CI, less brandable as a specification. |
| **`truthcli`** | 8 | Free | Free | Free | Free | Inverted `clitruth`. |
| **`guardcli`** | 8 | Free | Free | Free | Free | Highlights Pillar 3 preflight/guardrails. Slightly security-scanner sounding. |
| **`pactcli`** | 7 | Free | Free | Free | Free | Contract-testing echo (like Pact for APIs, applied to CLIs). Strong analogy for developers who know contract testing. |
| **`cmdvouch`** | 8 | Free | Free | Free | Free | `cmd`-prefixed version of `clivouch`. |
| **`cmdgauge`** | 8 | Free | Free | Free | Free | `cmd`-prefixed version of `cligauge`. |
| **`verbcheck`** | 9 | Free | Free | Free | Free | Focuses on verb taxonomy (`doctor`/`status`/`plan`/`explain`). A bit narrow for all Four Pillars. |
| **`verbspec`** | 8 | Free | Free | Free | Free | Clean spec name if verb taxonomy were the whole story; slightly narrow. |
| **`argvspec`** | 8 | Free | Free | Free | Free | Very hacker-friendly ("spec for argv interfaces"). Great on Lobsters/HN, narrower mainstream search volume than `cli`. |
| **`argvcheck`** | 9 | Free | Free | Free | Free | Technical and unambiguous; longer to type. |
| **`binvouch`** | 8 | Free | Free | Free | Free | Emphasizes black-box binary testing (works on Go, Python, Rust, Bash binaries alike). |
| **`shellvouch`** | 10 | Free | Free | Free | Free | Clear, but 10 chars and risks confusion with POSIX shell-script linters (`shellcheck`). |
| **`shellgauge`** | 10 | Free | Free | Free | Free | Same trade-off as `shellvouch` (10 chars, sounds like bash-script tooling). |
| **`agent-cli-spec`** | 14 | Free | Free | Free | Free | Current working name. Maximum literal Google/GitHub SEO for the repo and spec, but too long as a daily CLI binary (requires a separate binary name like `clilint` or `vericli`). |

## Backups (Minor Conflicts or Taken Single-Word Names)

Keep only if you want a separate repo name vs. binary name, or don't care about a taken PyPI/npm/GitHub-user slot.

| Name | Len | PyPI | npm | GitHub user | Notes |
|---|---|:---:|:---:|:---:|---|
| `clicheck` | 8 | Taken | Free | Taken | Current binary name in `cmd/clicheck/`; PyPI + GitHub user already occupied. |
| `clispec` | 7 | Taken | Taken | Taken | Taken across all three registries. |
| `agentcli` | 8 | Free | Free | Taken | High search relevance, but GitHub user `agentcli` is taken. |
| `cmdspec` | 7 | Free | Free | Taken | Free on PyPI/npm, GitHub user taken. |
| `cmdtruth` | 8 | Free | Free | Taken | Free on PyPI/npm, GitHub user taken. |
| `clidoctor` | 9 | Free | Free | Taken | Free on PyPI/npm, GitHub user taken; also overlaps with the `doctor` subcommand inside the spec. |
| `gatecli` | 7 | Free | Free | Taken | Free on PyPI/npm, GitHub user taken. |
| `calipr` | 6 | Free | Free | Taken | Great `tillr`-style 6-char name, free on PyPI/npm, GitHub user taken. |
| `clipact` | 7 | Free | Taken | Free | npm taken. |
| `cliprobe` | 8 | Free | Taken | Free | npm taken. |
| `cliproof` | 8 | Free | Taken | Free | npm taken. |
| `cliguard` | 8 | Free | Taken | Free | npm taken. |
| `keelcli` | 7 | Free | Taken | Free | npm taken. |
| `probecli` | 8 | Free | Free | Taken | GitHub user taken. |
| `proofcli` | 8 | Taken | Free | Free | PyPI taken. |
| `opcli` | 5 | Free | Taken | Taken | Too close to 1Password's `op` CLI anyway. |
| `aocli` | 5 | Taken | Free | Free | PyPI taken; obscure acronym ("agent-operable"). |
| `plumb` / `vouch` / `assay` / `keel` / `kedge` | 4–5 | Taken | Taken | Taken | All clean single English words are squatted on PyPI + npm. |

## Final Recommendation

1. **Primary pick: `clilint`**
   - **Why:** Best combination of **instant discovery** and **zero-friction daily use**. Every developer already knows the `<thing>lint` pattern (`eslint`, `hadolint`, `golangci-lint`, `markdownlint`), so `brew install mschulkind-oss/tap/clilint`, `clilint check ./mycli --level 2`, and *"our CLI passes `clilint` L2"* need zero explanation. Free on PyPI, npm, and GitHub, 7 characters, easy to type, and works cleanly as repo + binary + Go module + YOLO pack + spec site (`clilint.dev/llms.txt`).
2. **Runner-up: `vericli`**
   - **Why:** If you want the **specification and honesty thesis** to feel co-equal with the linter (rather than "just a linter"), `vericli` is 7 chars, 100% free everywhere, sounds like a real standard (*"`vericli` L1–L3"*), and carries *verify* + *truth* right in the name.
3. **Runner-up (badge-first): `clicert`**
   - **Why:** Best if you imagine projects putting *"Passes `clicert` L2"* badges in their READMEs.

*(Note: Once you pick the winner, resolve `OQ-1` in [roadmap.md](../roadmap.md), rename `go.mod`, `cmd/clicheck/`, `.goreleaser.yaml`, and `README.md` install commands to match before cutting `v0.1.0`.)*
