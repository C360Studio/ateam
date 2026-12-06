# Tasks: decision-cache-479

## 1. Approval

- [ ] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 `MergeForgeCards` copies a cached non-marker decision onto a returned card with none only when the returned card has `CommentsUnread` or is a closed issue (`Column == "done"`, not a PR), and copies the `resolved -> <column>` marker only when the returned card's column is not `needs-decision` (premise: `state.go:2014-2019` copies unconditionally). Accept: the scenario's three cases hold; hold reasons unchanged.
- [x] 2.2 History test against a test-owned reference model derived from the scenario: open issue with a decision, sync without it (comments read) → no decision and no Q3; same with `CommentsUnread` → kept; closed issue → kept; needs-decision → resolved marker → label re-added → no marker and no Q3. `TestPropMergeForgeCardsHistory`'s model updated to the rule, with its generator extended to emit decisions, `CommentsUnread` and closed issues so each branch is reached (assertion activation counted). Mutation restoring the unconditional copy shows `detection`.
- [x] 2.3 Spec delta applied; `task verify` and `ateam doctor --check` green; evidence recorded here. Gate files: this change will touch none (`internal/state/` and `openspec/` only).

### Evidence

- 2.1: `mergedDecision` (`internal/state/state.go`) applies the marker rule before the non-marker rule, as the judge's ruling asks; a PR never keeps a cached decision even with `CommentsUnread` (#649 extends that flag to PRs).
- 2.2 Decision: generated checks used (the history is order-dependent). `TestPropMergeForgeCardsHistory` (testing/quick, seed 1320, 100 histories of 3–14 steps) checks the reference model `refDecision`, written from the scenario, with every rule branch counted as reached (`read`, `marker cleared/written/kept`, `pr dropped`, `unread or closed kept`, `read and dropped`); `TestMergeForgeCardsDecisionHistory` holds six literal histories (the #477 reword, unread then read, closed, PR, reworded, addendum re-ask) and asserts Q3 through `computeQueue`.
- 2.2 Mutation (`task mutate:check`, `state.go` SHA-256 unchanged): mutant A (unconditional copy restored, PR exclusion removed) → `detection` in both tests; mutant B (marker never cleared) → `detection` in both tests.
- 2.2 `TestGitHubSyncPartialFailureAndLocalCardPreservation`: its fake `gh` listed the open issue #99 as closed too, so the closed copy (no `CommentsUnread`) won; the fake now answers closed lists `[]` as real `gh` does, and mutant C (ignore `CommentsUnread`) → `detection` there.
- 2.3: the delta is applied to `openspec/specs/harness/spec.md` when this change is archived. `task verify` exit 0, `ateam doctor --check` exit 0, all on a clean tree at the commit before this evidence edit (`ateam bench --selftest` also exited 0 then; #565 has since removed it). After merging `main` at 2d6bec6 (#611, #612, #470), the spec delta was rebuilt on the current Requirement text, keeping #612's scenario. After the judge's re-approval at sha256:759fe0579d1f, `task verify` exit 0 and `ateam doctor --check` exit 0 on a clean tree at 9ece045.
- 2.2 Not covered: a live `gh`/Gitea sync; reading closed issues' comments (non-goal).

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
