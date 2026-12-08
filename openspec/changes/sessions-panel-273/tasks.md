# Tasks: sessions-panel-273

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md` and `design.md`. Hold: OPEN-Q proposal awaits owner approval

## 2. Server

- [ ] 2.1 Add `state.WorktreeSessions(st *State) []WorktreeSession` per D1 and D3 (premises `internal/state/writerstatus.go:34-70` `ReadWriterStatus`, `state.go:3696-3716` handoff lines and staleness, `state.go:3720-3723` worktree slots, `prune.go:26` `PruneVerdict`, `state.go:3661` host owner). Accept: Go test over a temp repo with two linked worktrees (one live lease, one exited-PID lease, one stale handoff, one clean merged branch) asserts each field against literals; `-race` green.
- [ ] 2.2 Add `Sessions []state.WorktreeSession \`json:"sessions,omitempty"\`` to `DashboardPayload` (premise `internal/web/server.go:318-333`). Accept: an `internal/web` test reads `/api/state` and finds `sessions`, and existing fields decode unchanged.

## 3. Board

- [ ] 3.1 Join `payload.sessions` to `OpsItem` by worktree path in `buildOpsItems`, and prefer a session's handoff over `worktreeHandoff` when the selected checkout's map lacks one (premises `ui/src/lib/board.ts:529-546`, `board.ts:549-700`). Accept: Vitest fixture with a live lease, a stale handoff and a prune candidate asserts the item fields.
- [ ] 3.2 Render in Current Ops per D2: lease line, prune verdict with its command in `<code>`, handoffs inside a region `aria-label="Agent-written handoff"` headed "Agent-written", separate from the git/forge `dl` (premises `ui/src/routes/+page.svelte:458-470`, `+page.svelte:536-566`); rename `Agent Claim` to `Claimed by` (premise `+page.svelte:719`). Accept: Vitest render test asserts the labels and that handoff text sits only inside the labelled region; `task ui:check` green.
- [ ] 3.3 Spec delta: the new Requirement in `specs/harness/spec.md`; every new test cites it. Accept: `task test:spec` and `task spec:check` green.
- [ ] 3.4 Mutation evidence (protocol § 3): drop the stale flag in 2.1 (`task mutate:check`), and render handoff text outside the region in 3.2 (`cp` + SHA-256). Accept: each reported as `detection`/`survivor`/`invalid`/`inconclusive`.

## 4. Close

- [ ] 4.1 `task verify` green; HAAG E5/R5 re-check noted in the PR.
- [ ] 4.2 After the approving review record, archive this change in a document-only commit and hand off `holding`.
