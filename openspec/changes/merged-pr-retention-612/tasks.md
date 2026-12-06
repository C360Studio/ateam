# Tasks: merged-pr-retention-612

## 1. Approval

- [x] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 `MergeForgeCards` keeps a cached `done` pull request card of the synced provider that the sync did not return when its `Branch` matches a `st.Git.Worktrees` branch or a `st.Handoffs` slot's branch (premise: `state.go:2024-2029` keeps only local and other-forge cards). Accept: such a card survives the merge unchanged; a `done` card with no worktree or slot, and an open card, are dropped.
- [x] 2.2 History test against a test-owned reference model derived from the scenario: sync with PR #5 merged, sync without it, then `WorktreePRStatus` reads `merged via #5`, `PruneVerdict` (with and without force) accepts it, and the handoff stale reason names `PR #5 is closed/merged`; the same history for PR #6 closed without merge reads `closed without merge (#6)` and `PruneVerdict` still refuses it with and without force (prune unchanged); a later sync returning #6 open replaces the retained card; then remove the worktree and slot, sync without them, and the cards are gone. Mutation dropping the retention shows `detection`. Generated checks: decided at implementation, with the reason recorded (the history is short and its orderings are enumerable).
- [x] 2.3 Spec delta applied; `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; evidence recorded here. Gate files: this change will touch none (`internal/state/` and `openspec/` only).

### Evidence (at e06712e)

- Code: `branchReferenced` and the `keepDonePR` branch in `MergeForgeCards` (`internal/state/state.go`).
- Test: `TestMergeForgeCardsKeepsReferencedDonePR` (`internal/state/retention_test.go`). Reference model: the expected card IDs, labels, prune verdicts (with and without force) and handoff reason at each step are literals taken from the scenario. History: sync with #5 merged, #6 closed, #7 merged on a handoff-only branch, #8 merged unreferenced, #9 open, plus a Gitea card; sync without (keeps #5, #6, #7 and the Gitea card); #6 returned open replaces its snapshot; worktrees and slot removed, sync without (only the Gitea card). Assertion activation: every step asserts the card set, so each check runs.
- Generated checks: not used. The predicate reads three inputs (done or open; branch referenced by a worktree, a handoff slot or nothing; returned or absent) and the history reaches each combination and each outcome-changing order; `TestPropMergeForgeCardsHistory` still covers random histories of unreferenced cards.
- Mutation (`task mutate:check`, all `detection`): retention disabled (`keepDonePR := false && …`); the `done` condition dropped (open #9 kept); the handoff-slot match dropped (#7 lost).
- Gates: `task verify` exit 0 on a clean tree (after `npm ci` in `ui/`); `ateam doctor --check` exit 0; `ateam bench --selftest` exit 0. `spec:check` warns on three scenario lengths, all copied unchanged from the live spec.
- After merging `main` at 0072737 (with #611's `MergeForgeCards` change for returned cards; this change's retention for absent cards kept beside it) in 978d6e1: `task verify` exit 0 on a clean tree; `ateam doctor --check` exit 0; the retention mutant again `detection`. `ateam bench --selftest` no longer exists (`unknown command "bench"`: the suite was removed on `main` by #565), so that gate is not run. The spec delta's copied Requirement text still matches the live `harness` spec.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
