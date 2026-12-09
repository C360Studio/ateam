# Proposal: run-tokens-745
Approved-by: cglusky (2026-12-09) sha256:a34e5ee21470

## Track

`design`: the change adds a spec Requirement (per-run token counts on the board) to the `harness` capability (protocol § 2 step 1). No gate file is touched; `design.md` holds the inventory and options.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Claude Code tokens come from Claude Code's own session transcripts** (recommended (a)). ateam reads only the token counts in the transcripts Claude Code already keeps, counting each response once, including subagents; it works without installing anything. The format is not documented, so it is labelled "observed format", like Codex. Claude Code deletes old transcripts (after 30 days by default), so the counts are totals of the transcripts still kept, not lifetime spending, and the board says so beside them. (b) The status line wrapper's figures: they are the size of the current context, not what a session spent, and need the wrapper installed. (c) Claude Code's telemetry export: documented, but every user would have to set up an exporter and ateam would need a receiver.
- **Codex tokens come from the session logs ateam already reads for usage** (recommended (a)). The same once-a-minute pass also keeps each session's folder and its latest running total. (b) A second pass over the same logs.
- **A worktree's tokens are every session that worked inside that worktree** (recommended (a)). Claude Code counts each response in the worktree folder it was made in, so a session that starts in the main checkout and moves into a worktree counts there from that point. Codex counts a whole session in the folder where it started, even if it later moves. Work in `.worktrees/` never counts for the main checkout too. The row adds up its sessions per host and says how many. A reviewer or judge started from the coordinator's worktree counts on the coordinator's row, and the main checkout's row adds up everything run there that the hosts still keep. (b) Only sessions that took the worktree's writer lease or handed off there: exact, but misses reviewers, judges and any session that never handed off.
- **Every host is shown on its own for every worktree; Antigravity and Gemini CLI always read unknown** (recommended (a), judge wording). Each row lists Claude Code, Codex, Antigravity and Gemini CLI. Claude Code and Codex show their totals or unknown with a reason; Antigravity and Gemini CLI always show "unknown: per-run token source not implemented", even when another host on the row has figures. Branch names are not used to guess which host worked there. (b) Add a database library to read Antigravity's undocumented conversation files.
- **Tokens load apart from the board and refresh once a minute while you look** (recommended (a)). Like the usage panel, so the first scan (about a second) never slows the board; later scans reread only files that changed. The counts appear in the selected worktree's session facts. (b) Fold them into the board's main load.
- **Counts are shown as each host recorded them, and damage shows unknown, never a smaller number** (recommended (a), completed by the judge). Claude Code shows input, cache write, cache read and output; Codex shows input (of which cached) and output; each with the age of the newest reading. A count the host recorded as zero shows 0; a count it did not record shows unknown. A damaged or unreadable record makes that host unknown on every worktree it could belong to, and on every worktree when ateam cannot tell which, rather than a total that silently leaves it out; a last line still being written is skipped. (b) Skip damaged records and add up the rest.

## Why

#745 (milestone 29): the owner watching hold-my-beer runs needs what each run spent. The #566 spike found the sources; #743's design found the status line carries only current context, not totals.

## What Changes

1. `internal/usage`: Claude transcript reader, Codex totals kept in the existing scan, per-worktree matching, per-file memo.
2. `internal/web/server.go`: protected read route `GET /api/tokens`.
3. `ui/src/lib`: token types, formatting and loader; Session facts shows the selected row's counts.
4. `openspec/specs/harness/spec.md`: Requirement *Per-run token counts on the board*.
5. Recorded fixtures holding only usage fields, ids, folders and times, no conversation text.

## Scope & Non-Goals

- **In-bounds:** the files above, their tests and this change.
- **Non-goals:** money cost; per-model split; separate reasoning tokens; Antigravity and Gemini CLI figures; history or charts; the `/runs` mobile view; any write.

## Definition of Done

- Each Current Ops row's session facts show all four hosts: Claude Code and Codex with input, output and cached counts, the newest reading's age and the session count, or "unknown" with a reason; Antigravity and Gemini CLI unknown; never 0 for a missing figure, a recorded 0 shown as 0.
- Go tests on recorded Claude and Codex fixtures and Vitest render tests, literal expectations, each citing the new Requirement, including a row worked by two hosts and damage that cannot be placed; a seeded generated check of deduplication, folder moves and rereads against a reference model; each new branch mutation-checked, outcomes in the PR.
- `task verify`, `task ui:e2e` and `ateam doctor --check` green.
