# Design: run-tokens-745

## Context

Opened in this run at `033585d`:

- `internal/state/sessions.go:12-31` `WorktreeSession` is one Current Ops row per git worktree (`Path`, `Branch`, lease, handoffs, prune); `:52` `WorktreeSessions` builds them per request. A "run" on the Sessions panel (#273) is this row.
- `internal/state/state.go:481,634` handoffs and the writer lease carry a `session_id`, filled from `ResolveEnvSessionID` (`:1404-1411`, ateam's own or the host's env var) or the hook payload. A session that never takes a lease or hands off in a worktree leaves no id there.
- `internal/usage/usage.go:19` `cacheTTL` 60 s; `:47-79` `Reader` caches one read for every request. `internal/usage/codex.go:23-33` `readCodex` walks every rollout under `$CODEX_HOME/sessions` (`:36-46`, `:49`) and `:132-160` `latestInFile` reads each file line by line each minute, skipping an unterminated last line; `:162` judges only `token_count` lines.
- `internal/web/server.go:63,85,111,818-824` one `usage.Reader`, served unchanged at `GET /api/usage` behind `validateReadRequest`.
- `ui/src/lib/usage.ts:121,156` `createUsageLoader` and `startUsageRefresh` (60 s, visible only); `ui/src/lib/UsagePanel.svelte:3-16` uses them; `ui/src/lib/SessionFacts.svelte:1-30` renders the selected row's facts, mounted at `ui/src/routes/+page.svelte:579`.
- Claude Code status line ([docs](https://code.claude.com/docs/en/statusline), read this run): `context_window.total_input_tokens`/`total_output_tokens` are "tokens currently in the context window, from the most recent API response", and `current_usage` is the last call only. So the #743 log (archived design D6) holds no session totals, as that design warned.
- Observed this run, Claude Code 2.1.340: `~/.claude/projects/<start-dir slug>/<session_id>.jsonl` and `<session_id>/subagents/agent-*.jsonl`; each `assistant` line has `cwd`, `sessionId`, `timestamp`, `message.id` and `message.usage` {`input_tokens`, `cache_creation_input_tokens`, `cache_read_input_tokens`, `output_tokens`}. One response is written as several lines with the same `message.id` and usage. `cwd` follows the session's working directory, so a session started in `main` that moves into a worktree records the worktree. Not documented.
- Observed this run, Codex CLI: rollout line 1 `session_meta.payload.cwd`; each `token_count` has `info.total_token_usage` {`input_tokens`, `cached_input_tokens`, `output_tokens`, `reasoning_output_tokens`, `total_tokens`}, cumulative for the session; `cached_input_tokens` is part of `input_tokens`. A codex judge launched from the coordinator worktree recorded that worktree as `cwd`.
- Observed this run, Antigravity CLI: per-conversation SQLite files under `~/.gemini/antigravity-cli/conversations/*.db` (protobuf blobs); no documented per-session token file. `go.mod` has no SQLite driver. Gemini CLI: not installed; superseded (#566).
- Judge ruling NO at `sha256:439a0e58c15e` (PR #762 comment 7559138244): keep D1, D2, D3, D5 (a); revise D4 and complete D6 with its replacement wording, adopted below; carry the mixed-host and unassignable-damage cases into spec and tests; distinguish recorded zero from absent; record the generated-check decision.
- Size here: 317 MB of Claude transcripts for this repository's slugs, 212 MB of Codex rollouts (306 files).

## Goals / Non-Goals

**Goals:** each Current Ops row shows, per host, its token counts as the host recorded them with the age of the newest reading, or "unknown" with a reason, never 0.

**Non-goals:** cost in money; per-model split; reasoning/thinking tokens apart; Antigravity or Gemini figures (D4); history or charts; any write; `/runs` mobile view; the #743 status line log.

## Decisions

**D1. Claude Code source: session transcripts.** (a) *Recommended:* read `assistant` lines' `message.usage` from transcripts (main and `subagents/`) under `$CLAUDE_CONFIG_DIR/projects` or `~/.claude/projects`, only in project folders whose name starts with the repository root's slug; count each `message.id` once (its last line); sum `input_tokens`, `cache_creation_input_tokens`, `cache_read_input_tokens`, `output_tokens`; labelled `observed format`. Works with no opt-in. Cost: an undocumented format, as Codex's already is. (b) The #743 status line log: documented, but current context only, not totals, and only after the opt-in wrapper. (c) OpenTelemetry: documented totals, but each user must configure an exporter and ateam would need an OTLP receiver. Forecloses nothing; (c) can replace (a) later. *Adopter seam:* none; Claude Code deletes transcripts after its retention period (30 days by default), so the counts are totals of retained transcripts, not lifetime spending, and the board says so beside them.

**D2. Codex source: the last `token_count` total per rollout.** (a) *Recommended:* in the scan `latestInFile` already makes each minute, also keep each file's `session_meta` `cwd` and its last `total_token_usage` with that line's timestamp; report `input_tokens`, `cached_input_tokens` and `output_tokens` as given. (b) A second scan: twice the reading of 212 MB. *Adopter seam:* none.

**D3. A run's tokens are the sessions that worked in its worktree.** (a) *Recommended:* match by working directory with path-component containment (`/a/b` contains `/a/b/c`, not `/a/bc`) and the longest matching worktree: Claude attributes each response by that response's own `cwd`; Codex attributes a whole session by the session's initial `cwd` (`session_meta`), so a Codex session that later changes folder still counts where it started. Longest match keeps `.worktrees/*` out of `main`. A row sums all its matching sessions per host and shows how many. So a codex judge started from the coordinator's worktree counts there, and `main` sums everything run in `main` that the hosts still keep. (b) Match by the `session_id` on the row's lease and handoffs: exact, but misses every session that never took a lease or handed off (reviewers, judges, the start of a run), and a coordinator-set `ATEAM_SESSION_ID` is not the host's id. (c) By branch prefix: one host, no sessions. *Adopter seam:* a session run from outside any worktree counts nowhere.

**D4. Each host is reported on its own; Antigravity and Gemini CLI are always unknown.** (a) *Recommended (judge ruling wording):* report and display each host independently for every worktree, reusing the existing fixed host-list convention (claude, codex, antigravity, gemini, `internal/usage/usage.go:81-88`). Claude Code and Codex show their available recorded totals or `unknown` with a reason. Antigravity and Gemini CLI always show `unknown: per-run token source not implemented`. A reading for another host never hides that unknown. No branch-prefix test is used. (b) Add a SQLite driver and protobuf decoding to read agy's undocumented conversation database: a large dependency for an internal format. *Adopter seam:* agy and Gemini work is never counted until a source is implemented.

**D5. Served apart from the board, cached.** (a) *Recommended:* `usage.Reader` also produces a per-path token report, served at `GET /api/tokens` with the same 60 s cache and read guard; the scan keeps, per file, its size, modification time and sums, and rereads only files that changed. The board loads it with the usage loader pattern (60 s, visible only) and the selected row's Session facts shows it. (b) Add it to `/api/state`: every board load waits on the scan. (c) No per-file memo: about 500 MB decoded a minute while the board is open.

**D6. Shown as given; damage is unknown, never a smaller number.** (a) *Recommended (judge ruling wording completes it):* Claude reads "input · cache write · cache read · output", Codex "input (of which cached) · output", each with `observed format`, the session count and the newest accepted reading time. A count the host recorded as 0 shows `0`; a count the host did not record shows `unknown`, never 0. Validate the identity and attribution fields needed to deduplicate and assign usage (Claude `message.id` and `cwd`; Codex `session_meta` `cwd`), as well as counts (integers ≥ 0) and timestamps. On a damaged or unreadable candidate file, mark the affected host unknown for every worktree that could be affected, naming the file and line. If trustworthy metadata cannot bound those worktrees (a Claude line whose `cwd` is lost, an unopenable file, a Codex file without a valid `session_meta`), mark that host unknown for all reported worktrees; do not silently omit the file. Preserve the explicit exception for an unterminated final line (still being written), and show the newest accepted reading time. An unreadable projects or sessions folder makes the host unknown everywhere; an absent one means no sessions. (b) Skip bad lines and sum the rest: a number that looks complete but is not.

## Risks / Trade-offs

- Both sources are undocumented and may change; the parsers fail to `unknown`, and the label says so.
- Transcripts hold conversation text. ateam decodes only the fields above, serves only counts, and fixtures keep only usage fields, ids, `cwd` and timestamps.
- The first read after start scans every file (about a second here); later reads only changed files.
- Totals are as recorded by the hosts; ateam does not check them against billing.

## Migration Plan

None: new read-only route and display.

## Testing

Recorded, trimmed fixtures: a Claude transcript with a response split over three lines, a subagent file, a session moving from `main` into a worktree, a torn last line, a bad usage line with a valid `cwd` (that worktree unknown only), a complete line with no `cwd` (Claude unknown on every worktree), a recorded `0` count beside an absent one; Codex rollouts with several `token_count` events, a `null` `info`, a nested worktree `cwd`, a session that changes folder after start, a file without `session_meta` (Codex unknown on every worktree); one worktree worked by both Claude Code and Codex, whose row also shows Antigravity and Gemini CLI unknown. Go tests: literal expected sums per path (hand-derived in the test), longest-path match, unknown reasons, memo rereads only a changed file (seam counting opens). Vitest: row rendering with literals, "unknown" never "0", a recorded `0` shown as `0`, the retained-transcripts note. Generated check (decision): the deduplication, movement and memo histories are order-dependent, so a seeded generated test (`testing.F` with a fixed seed corpus, run as examples under `task test:unit`) builds random histories — responses split across lines, `cwd` moves between nested worktrees, appends, truncations, removals and unchanged files between reads — and compares each read with a test-owned reference model computed from the generated events (distinct ids per longest-containing worktree), never from parsing; it records the seed and proves boundary reach (a split id, a nested path, a truncation) by counting hits. Parse and damage rules are covered by the fixture examples above, one per branch. Each branch mutation-checked.

## Open Questions

None needs a ruling beyond the decisions above; each names its recommended option.
