# Design: sessions-panel-273

Drafted by claude (opus, medium) with the design skill, in the developer run that claimed #273 (no separate architect run; ADR 0003's default for this role is frontier/high).

## Context

Opened in this session at `origin/main` 0bd4066:

- `/api/state` returns `DashboardPayload{ModelRouting, State, PickupText, Tasks, Repos, ActiveRepo}` from `state.Refresh` of the selected checkout (`internal/web/server.go:318-333`, handler `server.go:335-352`). `State.Handoffs` and `State.Writer` are that checkout's own cache (`internal/state/state.go:654-658`); no other worktree's handoffs or lease are in the payload.
- `state.Worktree` carries path, head, branch, agent, subject, dirty, ahead/behind, merged (`state.go:544-555`): no lease, handoff or prune fields.
- Pickup reads each linked worktree's own handoff slots (`state.go:3696-3723`, `readWorktreeHandoffSlots`), judges staleness at that worktree's head (`state.go:3710`, rules `state.go:1098-1140`), marks `prune candidate` via `PruneVerdict` (`state.go:3600-3602`, `prune.go:26`), names the forge cache age behind labels (`state.go:3588-3590`), and names a host-created branch's owner (`state.go:3661-3690`). It prints only the main checkout's writer lease (`state.go:3365-3389`).
- `ReadWriterStatus(root)` classifies any checkout's lease as `live`/`stale`/`unknown` with a reason (`pid exited`, `other host`, `pid alive past ttl`, …) and never fails (`internal/state/writerstatus.go:34-70`).
- `PruneVerdict(wt, agent, currentPath, force)` is judged for one agent; another agent's worktree reads `owned by <agent>` (`prune.go:58-60`). `ateam state prune` takes `--agent` and `--dry-run`.
- Board: Current Ops lists one row per worktree from `buildOpsItems` (`ui/src/lib/board.ts:549-700`), picks a handoff only from `state.handoffs`/`last_handoff` (`board.ts:529-546`), and renders goal, PR, `writerStatus` and constraints in one `dl` (`ui/src/routes/+page.svelte:536-566`) with no agent-text boundary. The cards table header reads `Agent Claim` (`+page.svelte:719`), a local assignment, not the forge claim (#273 comment, F6).
- The #273 comment's "superset #302" is now a closed, unrelated issue (commit statuses, v0.4.0); the owner placed #273 first in v0.6.0 on 2026-12-08, so the panel lands on this board.

## Goals / Non-Goals

Goals: every worktree row on the board shows its lease, handoffs (with staleness reasons) and prune verdict with its command, judged by pickup's and prune's own code, with agent-written text fenced off (HAAG E2, E3, E5, R5). Rename `Agent Claim`.

Non-goals: writes of any kind, new endpoints, pickup text changes, mobile `/runs`.

## Decisions

### D1. Where session facts are computed

- **(a) Recommended: one `state.WorktreeSessions` function, sent as `sessions` on the dashboard payload.** It loops `st.Git.Worktrees` and, per worktree, calls `ReadWriterStatus(wt.Path)`, `readWorktreeHandoffSlots` plus the selected checkout's slots for that branch, `handoffStaleReasonsAt`, `PruneVerdict(wt, owner, "", false)`, and the cache age. Cost: ~80 lines Go plus tests. Blast radius: one additive JSON field; the hook path never calls it. Forecloses nothing.
- (b) Add lease/handoff/prune fields to `state.Worktree`. They would persist into every `.ateam/state.json` and be read by the session-start hook. Forecloses keeping the cache small.
- (c) Parse `PickupText` in the UI. Zero Go, but couples the board to wording that changes often; no staleness reasons.

Adopter seam: `/api/state` gains `sessions`; a client ignoring it sees no change. Doing nothing leaves linked worktrees showing `no handoff recorded`.

### D2. Where the board shows them

- **(a) Recommended: extend Current Ops.** Each `OpsItem` gains `lease`, `prune` and `handoffs` from the matching session (joined on worktree path). The detail view adds a lease line and a prune line (verdict, source, command in `<code>`), and a separate `<section aria-label="Agent-written handoff">` headed "Agent-written" holding goal, done-when, checks and age/stale. The selected-checkout handoff logic stays as fallback. Cost: ~60 lines Svelte/TS. Forecloses nothing.
- (b) A new Sessions panel. Matches the issue's wording, but repeats Current Ops' worktree list, so two lists of the same rows can disagree.

Adopter seam: none (board only).

### D3. Whose prune verdict

- **(a) Recommended: the row's owning agent** (branch prefix, or the review-checkout prefix), shown with `ateam state prune --agent <owner> --dry-run`. Host-created branches read `no agent prefix (host-created branch)` and show no command. Matches what that agent's own prune would do.
- (b) The agent running `ateam serve`. Every foreign row reads `owned by <agent>`, which tells the owner nothing.

Adopter seam: the shown command is advice; prune re-checks everything when run.

### D4. Labelling sources (no options; follows HAAG E3)

Lease shows `ReadWriterStatus`'s state and reason verbatim (`live`, `stale: pid exited`, `unknown: other host`). Prune candidate and merged labels name the forge cache age pickup prints. Stale handoffs list their reasons.

## Risks / Trade-offs

- `/api/state` reads each worktree's `.ateam/` files: N small reads per load, off the hook path. Acceptable for tens of worktrees.
- Process liveness is judged on the serve host; a lease from elsewhere honestly reads `unknown`.
- Handoff text is untrusted agent output; Svelte escapes it, and the region label makes its origin visible.

## Migration Plan

None: additive field and UI. Older boards ignore `sessions`.

## Open Questions

None needing a ruling beyond D1–D3 (recommended options marked).
