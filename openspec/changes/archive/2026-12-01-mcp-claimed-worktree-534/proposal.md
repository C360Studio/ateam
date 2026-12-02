# Proposal: mcp-claimed-worktree-534
Approved-by: Coby Leuschke (2026-12-01) sha256:4d4d63f9eec7

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **An agent can tell the ateam MCP tools which checkout to act on.** Both tools take an optional checkout folder. When an agent working in a claimed worktree passes it, pickup, handoff and task runs act on that worktree: the handoff lands in the worktree's slot and is posted on its pull request. A folder outside this repository's checkouts is refused. Without it, the tools act where the client started them, as today.
- **A handoff that would land in the wrong checkout is refused instead of saved.** When an agent omits the folder but ateam can see that the same session is working in another checkout of this repository, a handoff is refused with the folder to pass, and nothing is saved or posted; pickup and the other read actions still answer, with a warning naming that checkout. When ateam cannot tell, nothing changes.
- **The pickup and handoff skills tell agents in a worktree to pass the folder.** Agents following the skills no longer write their handoff to the main checkout.

## Why

#534. The MCP server runs in the directory the client launched it from (`cmd/ateam/main.go:36-41`, `internal/mcpserver/server.go:105`), usually the main checkout. A Claude Code session that claims `.worktrees/<agent>-<topic>` keeps that server, so `ateam_state handoff` saved under `claude@main` and printed `PR comment: skipped (no open PR for branch)` while the worktree's draft PR was open. The pickup skill tells agents to prefer the MCP tool, so following the skill loses the handoff.

## What Changes

1. `ateam_state` and `ateam_task` gain an optional `dir` argument: a checkout root of this repository (the main checkout or a linked worktree). Every action of the call runs against it; anything else is an error before any state is read or written.
2. Without `dir`, when the calling session's live writer lease sits in exactly one other checkout of this repository, `handoff` returns an error naming `dir: <that checkout>` and writes and posts nothing; other `ateam_state` actions append a warning line naming it.
3. Pickup and handoff skills, `docs/mcp.md`, and a harness spec Requirement describe `dir`.

## Scope & Non-Goals

- **In-bounds:** `internal/mcpserver/server.go`, a lease lookup across checkouts in `internal/state`, their tests, the two skills, `docs/mcp.md`, the harness spec.
- **Non-goals:** MCP resources and prompts (they take no arguments; they keep the launch checkout); reading a herdr pane's cwd; restarting or re-rooting the server; the stale-build comparison (#535); agy/session identity (#540); the CLI, which already acts on its working directory.

## Definition of Done

- Tests with `task mutate:check` detections: `dir` naming a linked worktree makes pickup report that worktree's branch and a handoff save in its slot; a `dir` outside the repository's checkouts is refused with cache and lease unchanged; without `dir`, a caller lease in another worktree refuses `handoff` (nothing written) and adds a warning to `pickup`; with no such lease, behaviour is unchanged; `ateam_task` with `dir` runs in that worktree.
- MCP schema stays under 300 tokens (`ateam doctor`).
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
