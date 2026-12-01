# Design: mcp-claimed-worktree-534

Drafted by claude (claude-opus-5-5, high), following the read-only design skill, from #534. Line numbers are at `000f3ff`.

## Context

- `cmd/ateam/main.go:36-41`: every subcommand, `mcp` included, resolves its root once from the process cwd (`findRepoRoot`, `:797`). `internal/mcpserver/server.go:105` (`Serve`) keeps that `root` for the process lifetime and passes it to every tool call (`:235-253`).
- `server.go:256-428` (`execStateTool`): refresh (`:300-304`), pickup provenance (`:314`), handoff save (`:333`) and PR post by branch (`:347`) all use `root`. `server.go:430-453` (`execTaskTool`): `taskrunner.ListTargets`/`Run` in `root`.
- Observed this session: the `ateam mcp` child of this Claude Code process (PID 62411) has cwd `/Users/coby/code/c360/ateam` (main) and `CLAUDE_CODE_SESSION_ID` equal to the session, after the session claimed `.worktrees/claude-mcp-claimed-worktree` (`lsof`, `ps eww`). So the server knows the caller's session but not its checkout.
- `internal/state/state.go:214-261` (`mcpCandidateRoots`): root, the main checkout and every linked worktree from `<commondir>/worktrees/*/gitdir`; `:263-288` (`InRepository`) uses it, prefix-matching (#151).
- Writer lease is per checkout: `state.go:1415` (`.ateam/writer.json`), written by hooks at session start and on `before-prompt`/`turn-end` (`internal/hook/hook.go:122-127`, `:186`, `:309`) in the hook's own root, which is its cwd (`main.go:36-41`). `state.go:721-750` (`isCallerActiveWriterLease`): live PID, under the 10-minute TTL, equal session id (or herdr pane / client PID without one).
- `.agents/skills/pickup/SKILL.md:14` prefers the MCP tool; `.agents/skills/handoff/SKILL.md:14,22` documents MCP handoff and `post`.
- MCP schema today: 1027 bytes, 257 tokens (`ateam doctor`); limit 300 (`server.go:22`).

## Goals / Non-Goals

- **Goals:** an MCP pickup/handoff/task call from a session working in a linked worktree acts on that worktree, or says it did not.
- **Non-Goals:** resources/prompts; re-rooting the server; #535 stale comparison; #540 identity.

## Decisions

### D1. How the caller names its checkout

- **A (recommended): optional `dir` on `ateam_state` and `ateam_task`.** Must equal (after `filepath.Clean` and `EvalSymlinks`) one of `mcpCandidateRoots(root)`; anything else, including a subdirectory, is `isError` before refresh, so it cannot redirect writes outside this repository's checkouts. The call then uses `dir` in place of `root` throughout. Cost: two schema properties (~12 tokens, to ~269), one resolver, one test file. Blast radius: tool calls that pass it. Forecloses nothing.
- **B: re-root the server per session** (track a "current checkout" set by pickup). No per-call argument, but hidden server state that outlives a worktree's removal and confuses a second agent sharing the server.
- **C: read the herdr pane's cwd.** Works only under herdr, where the pane already starts in the worktree, so it misses the reported case (Claude Code outside herdr).
- **Adopter seam:** agents pass `"dir": "<worktree root>"` as the updated skills say. Doing nothing keeps today's behaviour plus D2's guard.

### D2. A call without `dir` while the session works elsewhere

- **A (recommended): refuse `handoff`, warn on the rest.** Scan the caller's live lease (`isCallerActiveWriterLease`) across `mcpCandidateRoots(root)`; if it is in exactly one checkout other than `root` and not in `root`, `handoff` returns `isError` naming `pass "dir": "<checkout>"` before any write or post, and other `ateam_state` actions append `WARNING: this session's writer lease is in <checkout>; pass "dir" to act there`. Passing `dir` equal to `root` overrides. Cost: one read of `.ateam/writer.json` per checkout per call (file reads, no subprocess). It turns today's silent misfiled handoff into a visible error, recoverable by retrying with `dir`.
- **B: auto-use that checkout.** No agent action, but a write goes to an inferred checkout; a lease left within its 10-minute TTL after the session moved back would redirect it silently.
- **C: no guard (D1 only).** Smallest; agents on old skills or clients that ignore the new argument keep losing handoffs silently.
- **Adopter seam:** none needed; the guard fires only when the lease shows a mismatch and stays silent when no lease or session is known.

## Risks / Trade-offs

- D2 depends on the hook writing the lease in the worktree, i.e. on the client running hooks in the session's current directory. Claude Code tracks `cd` into the worktree for its own cwd; whether its hooks follow is verified in task 2.2. Where they do not (or no session id reaches the server), D2 stays silent and D1 still works.
- Two checkouts holding the caller's lease (main and a worktree) stay silent under D2: ambiguous, so no guess.
- The pickup header's MCP stale check (`server.go:314`) then compares against the worktree's HEAD; #535 owns that comparison.

## Migration Plan

None: `dir` is optional; existing calls behave as before unless D2's mismatch holds.

## Open Questions

- **Q1 (owner ruling): D1, per-call `dir`.** Recommended: A.
- **Q2 (owner ruling): D2, refuse/warn, auto-use, or no guard.** Recommended: A.
