# Design: usage-reader-742

## Context

Opened in this run at `0bd4066`:

- `internal/web/server.go:94-108` registers every `/api/*` route; `:116-118` answers an unknown `/api/` path with 404 (*Unknown API paths*).
- `internal/web/server.go:186-196` `validateReadRequest`: GET only, refuses cross-site, then `authorizeAPIRequest` (`:132`) applies the loopback-or-token rule. `handleShortcuts` (`:790-803`) is the pattern for a read that needs no dashboard: validate, read, `writeJSON`.
- `internal/web/server.go:49-62` `Server` holds `now func() time.Time` (`:59`) that tests replace; `s.mu` guards repo selection and is held by `handleState` for the whole build (`:340-341`), so a two-second command must not run under it.
- `openspec/specs/harness/spec.md:524` *Board state and authenticated API access* covers protected reads; no Requirement names usage.
- No usage code exists: `git log -S 'remaining_fraction'` and `git log -S 'token_count'` return nothing.
- `agy usage --json` (agy 1.5.25, run here, 2.1 s wall): `command.data.groups[].{name, buckets[]}`, each bucket `{id, name, window: "weekly"|"5h", remaining_fraction: float, reset_time: RFC 3339}`; an unused group's buckets carry `remaining_fraction: 1` and `reset_time: "1970-01-01T00:00:00Z"`.
- Codex 0.174.0: 275 `rollout-*.jsonl` files under `~/.codex/sessions/YYYY/MM/DD/`, largest 2.7 MB; lines holding tool output exceed 64 KiB. A usage line is `{"timestamp": RFC 3339, "type": "event_msg", "payload": {"type": "token_count", "info": {...}, "rate_limits": {"primary": {"used_percent", "window_minutes", "resets_at": unix s}, "secondary": null|{...}, "plan_type", ...}}}`; `rate_limits` can be null. Codex honours `CODEX_HOME` in place of `~/.codex`.

## Goals / Non-Goals

**Goals:** `/api/usage` gives each host's figures exactly as the host wrote them, with the time of the reading, or `unknown` with a reason; never `0` for absence (HAAG R4).

**Non-goals:** UI (#744), Claude Code acquisition (#743), per-session tokens (#745), Codex `app-server`, any network call or credential read of ateam's own.

## Decisions

**D1. When Antigravity is run.** (a) *Recommended:* on request, the result (success or failure) kept 60 s in a reader guarded by its own mutex, so concurrent requests share one run; `exec.CommandContext` with fixed arguments, no shell, 10 s timeout. Cost: ~40 lines. A reading is at most 60 s older than the request, and its `read_at` says so. (b) Every request: 2 s latency and one process per poll. (c) Background ticker: runs while nobody watches and needs shutdown wiring in `ateam serve`. Forecloses nothing; the TTL is one constant. *Adopter seam:* none; `ateam serve` gains a route, no config.

**D2. Codex reading time and file choice.** (a) *Recommended:* walk `$CODEX_HOME/sessions` (default `~/.codex/sessions`) for `rollout-*.jsonl`, order by modification time newest first, and take the last `token_count` line with non-null `rate_limits` from the first file that has one; `read_at` is that line's `timestamp`. Lines are read with `bufio.Reader` (no 64 KiB limit) and decoded only when they contain `"token_count"`; no other line content is kept or returned. Cost: one directory walk (275 stats here) and one file read per request. (b) `read_at` = file read time: fresh-looking age on a stale figure, which is what R4 forbids. (c) Pick the file by name (session start time): a long session started yesterday loses to a short one today. *Adopter seam:* a user without Codex gets `unknown: no Codex session logs`.

**D3. Units.** (a) *Recommended:* native fields: Antigravity windows carry `remaining_fraction` (0–1) and `window` (`weekly`, `5h`) per group; Codex windows carry `used_percent` (0–100) and `window_minutes`, plus `plan_type`. Each host carries `stability`: `documented` for Antigravity, `observed format` for Codex. (b) Normalise to remaining: one UI shape, but a number no host wrote, and Codex's `used_percent` could exceed 100 under overage. *Adopter seam:* #744 renders per host; it reads the field name, not a guess.

**D4. Validation.** (a) *Recommended:* the whole host is `unknown` with a reason when its source is missing, unreadable, not JSON, lacks a required field, has a fraction outside 0–1 or a percent outside 0–100, or yields no window. `reset_time` at the Unix epoch, or Codex `resets_at` 0, is omitted rather than shown as 1970. (b) Keep the windows that parse: a dropped window reads as nonexistent. *Adopter seam:* a format change in Codex surfaces as `unknown: unparseable ...`, not wrong numbers.

**D5. Hosts listed.** (a) *Recommended:* always four entries, in order `claude`, `codex`, `antigravity`, `gemini`; `claude` is `unknown: no authorized source yet (#743)`, `gemini` is `unknown: Gemini CLI exposes no readable usage`. (b) Only hosts with a source. *Adopter seam:* #743 replaces the `claude` entry's reader without changing the shape.

Response shape (D1–D5): `{"hosts": [{"host", "status": "ok"|"unknown", "reason"?, "source", "stability"?, "read_at"?, "plan_type"?, "windows"?: [{"group"?, "window"?, "window_minutes"?, "remaining_fraction"?, "used_percent"?, "resets_at"?}]}]}`; `windows`, `read_at` and every figure are absent on `unknown`. Pointer fields keep a real `0` distinct from absence.

## Risks / Trade-offs

- Codex's format is undocumented and can change; D4 turns a change into `unknown`, which the `stability` label explains.
- Rollout files contain the user's conversation. The reader keeps only the decoded `rate_limits`, never logs a line, and the fixtures hold usage lines only.
- `agy usage` itself contacts Google; that is the user's own CLI acting on its own credential, which #566 accepted.
- The walk grows with Codex history. `// shortcut:` marks it, to bound by date directory if a walk exceeds 50 ms.

## Migration Plan

Single PR; a new read route and package. Nothing to migrate.

## Testing

Examples suffice; no generated check: each parser is a fixed decode followed by independent range checks, with no interacting size limits, laws or histories (protocol § 3). Fixtures: the recorded `agy` output above; agy not found, timeout (a fake binary sleeping), non-JSON, fraction 1.2, missing `buckets`; Codex lines: last event wins, null `rate_limits` skipped, secondary null, percent 120, a 100 KiB line before the event, newest-by-mtime file without an event falling back to the next. Cache: a counter fake proves two requests inside 60 s run once and one after 60 s runs again (`now` injected). Each branch gets a `task mutate:check` record.

## Open Questions

None beyond D1–D5; each is answered by its recommended option unless the owner names another.
