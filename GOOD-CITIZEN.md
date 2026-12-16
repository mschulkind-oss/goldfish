# Being a Good Citizen: Guidance for Batch & Unattended CLIs

> **Status:** Opt-in, directional recommendations — **not** normative L1–L3 conformance requirements.
>
> This guide applies to **batch, background, and unattended utilities** (tools meant to saturate CPU/I/O, manage caches or artifacts, or run unattended in shared hosts and jails). Simple interactive CLIs don't need most of this.
>
> **There is no single right implementation.** Every section below describes a real failure mode observed in shared/jailed environments and directional patterns that prevent it. Treat these as good-neighbor craft — duck-type them however fits your tool (XDG vs. flags vs. env vars, startup sweep vs. LRU cap, `nice` vs. cgroup wrappers).

---

## 1. Storage Tiering, Canonical Data & Secret-Free Shared Caches

In modern shared hosts and isolated jails, mixing irreplaceable user data, config, high-churn indexes, huge rebuildable caches, and throwaway scratch in one directory causes three recurring failures: users don't know what needs backing up, copy-on-write filesystems hit metadata lock storms, and isolated jails duplicate tens or hundreds of gigabytes of caches.

**Directional recommendations:**
- **Separate storage by durability and role** with convention-over-configuration XDG defaults and explicit env/flag overrides (`--data-dir`, `--config`, `--db-path`, `--cache-dir`):
  1. **Canonical / irreplaceable user data** (`$XDG_DATA_HOME`, e.g. `~/.local/share/<tool>`, or an explicit repo store): important records the user would want backed up or synced (ticket stores, ledgers, user-authored state).
  2. **Configuration** (`$XDG_CONFIG_HOME`, e.g. `~/.config/<tool>`): user preferences, policy, and settings.
  3. **Runtime state & rebuildable indexes** (`$XDG_STATE_HOME`, e.g. `~/.local/state/<tool>`): derived SQLite/FTS indexes, WALs, cursors, and logs that can sit on fast local disk and be rebuilt or rotated without losing canonical data.
  4. **Rebuildable caches** (`$XDG_CACHE_HOME` or tool-specific cache env vars like `GOCACHE`, `UV_CACHE_DIR`): downloaded packages, compiled artifacts, models, snapshots.
  5. **Ephemeral scratch** (`$TMPDIR` / `/tmp`): throwaway build dirs, test tempdirs, Unix sockets, lockfiles. Safe to wipe on restart.
- **Make implicit storage choices visible:** Whenever a tool initializes, installs, or creates directories implicitly on first run, print a concise summary (and expose a read-only `info` / `paths --json` view) showing which paths hold canonical data (worth backing up), config, rebuildable state/caches, and scratch. Operators and agents shouldn't have to hunt through dot-folders to know what was created or where important data lives.
- **Avoid invisible per-worktree silos:** Prefer storing rebuildable caches and snapshots under one shared root rather than duplicating them per checkout. If artifacts must live inside each checkout or git worktree (e.g. `<worktree>/.<tool>/snapshots`), have `gc`/`prune` and `paths --json` enumerate sibling git worktrees or registered checkouts so running `gc` from the main repo never reports `(none)` while a sibling worktree holds hundreds of gigabytes.
- **Keep caches secret-free and separate from config/credential roots:** Never store tokens, keys, or auth state inside a cache directory (or caches inside a credential root). That lets operators safely bind-mount one shared host cache across multiple isolated jails to deduplicate disk space without leaking credentials.
- **Preserve shared compiler & package caches when isolating `HOME`:** Test harnesses and batch runners that isolate `HOME` per run should preserve shared, secret-free cache env overrides (`GOCACHE`, `GOMODCACHE`, `CARGO_TARGET_DIR`, `UV_CACHE_DIR`) — or scrub ephemeral `home/.cache` right after each run — so 40 isolated runs don't rebuild 40 separate multi-hundred-megabyte compiler caches.
- **Prefer executable-relative asset lookup over `$HOME`-relative paths:** Launcher wrappers and multi-binary suites should locate bundled read-only data relative to `os.Executable()` (e.g. `<prefix>/share/<tool>`) rather than assuming `$HOME/.local/share/<tool>` exists, so isolated-`HOME` runs and non-jail installs work out of the box.
- **Handle shared, read-only, or bind-mounted paths gracefully:** Expect a shared cache mount to be read-only (`EROFS`) or written concurrently by another jail (prefer content-addressed/atomic-rename writes and fall back to local scratch). In containerized environments, remember that bind-mountpoints cannot be `rmdir`'d (`EBUSY` when running `cargo clean` on a bind-mounted `target/` — empty contents instead of removing the mountpoint), and per-side shadow mounts can hide host-side `build*/` disk usage from in-jail `du`.
- **Graceful spillover for tmpfs:** If a batch tool uses `/tmp` (often RAM-backed tmpfs), consider spilling large scratch over to a local disk tier (`<TOOL>_SCRATCH_DIR`) when tmpfs headroom is low.

---

## 2. Bounded Disk Growth & Zero-Maintenance Defaults

Unattended tools should be safe to pick up at a moment's notice and forget about — never relying on a human remembering to run `<tool> gc` before a disk fills up.

**Directional recommendations:**
- **Ship default retention caps out of the box:** Every cache, log, artifact, snapshot, or worktree directory a batch tool creates benefits from a sensible default size cap, age TTL, or keep-N limit enforced automatically (on write, on startup, or on a quiet tick).
- **Check filesystem headroom before heavy writes:** Static per-tool caps don't protect a shared multi-tenant volume when multiple tools or worktrees grow together. Before creating large snapshots, builds, or caches, consider checking free space (`statfs`) against a soft headroom floor and triggering bounded auto-GC before hitting a hard refusal or `ENOSPC`.
- **Sweep orphans on startup:** Clean up stale tempdirs, dead lockfiles, and orphaned scratch directories automatically rather than letting crashed runs leak disk forever.
- **Keep SQLite WALs bounded:** Long-running tools using SQLite in WAL mode should configure `busy_timeout`, `journal_size_limit`, and periodic or shutdown `PRAGMA wal_checkpoint(TRUNCATE)` — and separate high-churn telemetry from small transactional state — so overlapping readers don't balloon `*.db-wal` into hundreds of megabytes.
- **Expose visibility when useful:** An optional `<tool> gc` / `prune` or read-only inventory (`--json`) helps operators see what a tool owns and reclaim space on demand.

---

## 3. Split Fetch From Work (Credentialed Host → Unprivileged Jail)

Sometimes a batch tool needs an artifact (a private package, dataset, snapshot, or API dump) that requires credentials the user does **not** want inside a restricted jail.

**Directional recommendations:**
- **Decouple acquiring from operating:** Design workflows so the credentialed *fetch* step can run on the host (manually, via a broker, or via a host-run helper) and drop its result into a mounted directory or shared cache, while the *work* step runs offline and uncredentialed inside the jail.
- **Support offline / local-input modes:** Flags like `--offline`, `--prefer-offline`, or `--from-path <dir>` let jailed runs consume pre-fetched artifacts cleanly without attempting network auth.
- **Emit the exact host fetch command on a miss:** If a jailed run lacks a required artifact and has no credentials to fetch it, fail fast and print the exact host-side command (or structured refusal) that fetches it into the expected path, rather than hanging or demanding host secrets inside the jail.

---

## 4. Network & Permission Transparency

Tools running in jails, containers, or restricted CI environments rarely have full host privileges. Being explicit about what is required versus optional prevents opaque failures.

**Directional recommendations:**
- **Distinguish required vs. optional capabilities:** Document or expose (e.g., via `doctor --json` conforming to [`schemas/doctor.schema.json`](schemas/doctor.schema.json) paired with `paths --json`, or a static capability view) which permissions are *required* (network egress, writable state dir, specific broker) and which are *optional* (`nice`/`ionice`, cgroup delegation, `CAP_BPF`, host keychain, read-write cache). In multi-helper workspaces, a dedicated repo-level `doctor` tool is cleaner than duplicating `doctor --json` into every small helper binary.
- **Degrade quietly on missing optional privileges:** If `ionice` returns `EPERM` inside a container, `/sys/fs/cgroup` is read-only (fall back to `yolo-cglimit` or `nice`), or a cache mount is read-only, log at most a single structured/debug notice and keep going.
- **Make network usage configurable:** Distinguish local-only binds (`127.0.0.1`) from bridged binds (`0.0.0.0`), honor proxy/offline settings, and distinguish long-lived streams (`watch`, `logs -f`) from bounded RPCs so brokers don't kill watchers at short timeouts.
- **Prefer file-based secrets over argv:** Support `--token-file` / env-file loading so secrets stay out of `ps` and work cleanly with brokered mounts.
- **Standardize preflight & approval handoff when gated:** For guarded actions, dry-run preflight (such as Goldfish's L3 Decision Envelope), structured refusals naming the exact blocking rule and next command, a distinct policy-refusal exit code, and an async `request_id` + non-polling `wait <id>` contract let external harnesses coordinate approvals cleanly.

---

## 5. OS-Native Scheduling & Resource Hooks (Don't Build a Scheduler)

Good-citizen batch tools don't invent their own fleet scheduler — they expose clean knobs and respect OS primitives so external managers (cgroups, `systemd`, `nice`/`ionice`, wrapper scripts) can layer limits cleanly.

**Directional recommendations:**
- **Honor cgroup v2 limits, not host `nproc`:** Inside a container or cgroup, default concurrency (`--jobs` / `--concurrency` / `GOMAXPROCS`) from cgroup CPU/memory quotas (`cpu.max`, `memory.max`) rather than total host cores, so a 4-CPU jail on a 30-core host doesn't stampede the machine.
- **Expose a simple concurrency knob:** A single `--jobs` / `--concurrency` flag (and/or env var) passed through to child workers makes external throttling trivial.
- **Yield background work by default:** Lower CPU/I/O priority (`nice`, best-effort `ionice`) for unattended background workers when permitted, degrading silently on `EPERM`.
- **Reap your entire process tree:** Put spawned child workers in a dedicated process group (`Setpgid`) or sub-cgroup and forward `SIGTERM`/`SIGINT` so cancellations exit quickly with zero orphan processes.
- **Bound every external call:** Put explicit timeouts on local IPC and subprocess calls, and never hold a global file lock (`flock`) across unbounded external calls.

---

## 6. Idle Hygiene, Backoff & Resumable Batch Jobs

Background daemons and long-running batch commands share a host with interactive humans and other agents.

**Directional recommendations:**
- **Zero idle writes and zero idle wakeups:** Don't rewrite unchanged state files on a fixed timer (diff bytes or track dirty state before writing). Prefer event-driven watchers (`fsnotify`, SSE, blocking `watch --once`) over tight `sleep` loops; where polling is unavoidable, use adaptive idle backoff.
- **Never hot-loop on a blocked or held state:** When an action is held waiting on an external condition, back off exponentially or park on a wake trigger rather than spinning and flooding logs/WALs.
- **Keep read-only paths lean:** Don't run eager GC sweeps or N-way subprocess fan-outs inside the constructor of fast read-only commands (`status`, `info`).
- **Checkpoint and resume long jobs:** Batch jobs expected to run more than a few minutes benefit from checkpointing progress to disk (`--resume`) and emitting a simple progress heartbeat (`progress: done/total`) so supervisors can distinguish "actively working" from "wedged" and recover cleanly after a timeout or restart.
