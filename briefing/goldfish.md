# Goldfish CLI Design

When designing, retrofitting, or reviewing a CLI in this workspace, read the `goldfish` skill and verify the binary with `goldfish check <bin> --level 1` (or `--level 3 --probes goldfish.json`).
Default to a plain, self-teaching, composable binary on `PATH` (*build for humans and the agents will follow*) rather than an MCP server, and keep always-loaded tool briefings to 1–3 lines so the live binary remains the single source of truth.
