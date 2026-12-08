# Tasks: sessions-panel-273

## 1. Approval

- [x] 1.1 Owner approves `proposal.md` and `design.md`. Done: judge approval at sha256:0351bf68edb5 under hold-my-beer (PR #747 comment 7533217649).

## 2. Server

- [x] 2.1 Add `state.WorktreeSessions(st *State, currentPath string) []WorktreeSession` per D1 and D3, passing the dashboard's selected checkout root through to `st.PruneVerdict(wt, owner, currentPath, false)` with the existing path and branch exclusions unchanged and no UI-side exclusion (premise `internal/web/server.go:318-333` `ActiveRepo`, premises `internal/state/writerstatus.go:34-70` `ReadWriterStatus`, `state.go:3696-3716` handoff lines and staleness, `state.go:3720-3723` worktree slots, `prune.go:26` `PruneVerdict`, `state.go:3661` host owner). Also expose `leaseElsewhere` alongside `ReadWriterStatus`'s state/reason (premise `writerstatus.go:46-83`), without changing `classifyWriterLease`. Accept: Go test over a temp repo with linked worktrees covering a live lease, an exited-PID lease, a fresh and an expired lease from another host (both carry the elsewhere reason; the expired one never reads `pid exited`), a stale handoff, a clean merged branch as prune candidate, an attached selected checkout and a detached selected review checkout at a closed PR head with no competing occupancy (both kept as `current checkout`), and a worktree occupied by the effective session versus another session, asserting each field against literals; `-race` green.
- [x] 2.2 Add `Sessions []state.WorktreeSession \`json:"sessions,omitempty"\`` to `DashboardPayload` (premise `internal/web/server.go:318-333`). Accept: an `internal/web` test reads `/api/state` and finds `sessions`, and existing fields decode unchanged.

## 3. Board

- [x] 3.1 Join `payload.sessions` to `OpsItem` by worktree path in `buildOpsItems`, and prefer a session's handoff over `worktreeHandoff` when the selected checkout's map lacks one; per D2 stop reading handoffs for `title`, `addresses`, `constraints`, `agent` and `extractPRRef` (premises `ui/src/lib/board.ts:529-546`, `board.ts:585-641`). Accept: Vitest fixture with a live lease, a stale handoff, a prune candidate, and an unmatched worktree whose handoff goal and addresses name a plausible PR asserts the item fields, that `title` is the generated label and that `prNumber` is empty for that worktree.
- [x] 3.2 Render in Current Ops per D2: lease line, prune verdict with its command in `<code>`, handoffs inside a region `aria-label="Agent-written handoff"` headed "Agent-written", separate from the git/forge `dl` (premises `ui/src/routes/+page.svelte:458-470`, `+page.svelte:536-566`); rename `Agent Claim` to `Claimed by` (premise `+page.svelte:719`). Accept: Vitest render test over the whole Current Ops surface (row list, detail, card drawer; premises `+page.svelte:472-505`, `+page.svelte:1400-1425`) asserts the labels, the advisory prune label with the selected checkout, and that handoff text and its PR reference appear only inside the labelled region; `task ui:check` green.
- [x] 3.3 Spec delta: the new Requirement in `specs/harness/spec.md`; every new test cites it. Accept: `task test:spec` and `task spec:check` green.
- [x] 3.4 Mutation evidence (protocol § 3): drop the stale flag in 2.1 (`task mutate:check`), and render handoff text outside the region in 3.2 (`cp` + SHA-256). Accept: each reported as `detection`/`survivor`/`invalid`/`inconclusive`. Done: four `detection`s (stale reasons dropped; `currentPath` not passed to `PruneVerdict`; handoff goal rendered in the facts section; handoff addresses fed to `extractPRRef`); records in PR #747.

## 4. Close

- [x] 4.1 `task verify` green; HAAG E5/R5 re-check noted in the PR. Done: verify, doctor --check and ui:e2e green; E5/R5 re-check in the PR #747 description.
- [ ] 4.2 After the approving review record, archive this change in a document-only commit and hand off `holding`.
