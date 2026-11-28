# Tasks: other-forge-pr-handoff-459

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Staleness reads only active-forge PR cards (premise: `internal/state/state.go:1089-1112` in `handoffStaleReasonsAt` matches the branch's PR cards and the goal's subject PR number with `isPRCard` and `cardPRNumber` against `st.Cards` from every forge; callers `HandoffStaleReasonsFor` `:1057` (used by `SetHandoffGuarded` `:842`, `refreshHandoffStaleness` prune `:1245`, pickup `:1275`, `:3218`, `:3577`) and the worktree handoff lines `:3460`, `:3575`; the active-forge rule is `cardForgeProvider(c) == st.Forge.Provider`, as `HandoffCommitStatuses` uses at `internal/state/commitstatus.go:731`). Accept: the issue's repro as a state test (GitHub active, Gitea configured, open `GH-PR-42`, merged `GT-PR-42`, goal `Review PR #42 comments` by S1, pickup as S2) asserting no reasons, the slot survives `refreshHandoffStaleness(true, …)`, and a guarded S2 write is refused; a control with merged `GH-PR-42` still stale; `task mutate:check` detection with the forge term removed.
- [ ] 2.2 PR label reads only active-forge PR cards (premise: `isPRClosedOnBoard` `:3262-3272` and the branch loop in `handoffPRLabel` `:3279-3285` match by number or branch across forges). Accept, with GitHub active: goal `Review PR #7` with open `GH-PR-7` and merged `GT-PR-7` labels `PR #7` (the base drops it), and an open `GT-PR-9` on the handoff branch alone gives no `PR #9` label; `task mutate:check` detection for each.
- [ ] 2.3 Harness spec delta applied at archive; `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
