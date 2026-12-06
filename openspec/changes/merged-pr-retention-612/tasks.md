# Tasks: merged-pr-retention-612

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 `MergeForgeCards` keeps a cached `done` pull request card of the synced provider that the sync did not return when its `Branch` matches a `st.Git.Worktrees` branch or a `st.Handoffs` slot's branch (premise: `state.go:2024-2029` keeps only local and other-forge cards). Accept: such a card survives the merge unchanged; a `done` card with no worktree or slot, and an open card, are dropped.
- [ ] 2.2 History test against a test-owned reference model derived from the scenario: sync with PR #5 merged, sync without it, then `WorktreePRStatus` reads `merged via #5`, `PruneVerdict` (with and without force) accepts it, and the handoff stale reason names `PR #5 is closed/merged`; the same history for PR #6 closed without merge reads `closed without merge (#6)` and `PruneVerdict` still refuses it with and without force (prune unchanged); a later sync returning #6 open replaces the retained card; then remove the worktree and slot, sync without them, and the cards are gone. Mutation dropping the retention shows `detection`. Generated checks: decided at implementation, with the reason recorded (the history is short and its orderings are enumerable).
- [ ] 2.3 Spec delta applied; `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; evidence recorded here. Gate files: this change will touch none (`internal/state/` and `openspec/` only).

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
