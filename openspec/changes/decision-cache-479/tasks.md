# Tasks: decision-cache-479

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 `MergeForgeCards` copies a cached non-marker decision onto a returned card with none only when the returned card has `CommentsUnread` or is a closed issue (`Column == "done"`, not a PR), and copies the `resolved -> <column>` marker only when the returned card's column is not `needs-decision` (premise: `state.go:2014-2019` copies unconditionally). Accept: the scenario's three cases hold; hold reasons unchanged.
- [ ] 2.2 History test against a test-owned reference model derived from the scenario: open issue with a decision, sync without it (comments read) → no decision and no Q3; same with `CommentsUnread` → kept; closed issue → kept; needs-decision → resolved marker → label re-added → no marker and no Q3. `TestPropMergeForgeCardsHistory`'s model updated to the rule, with its generator extended to emit decisions, `CommentsUnread` and closed issues so each branch is reached (assertion activation counted). Mutation restoring the unconditional copy shows `detection`.
- [ ] 2.3 Spec delta applied; `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; evidence recorded here. Gate files: this change will touch none (`internal/state/` and `openspec/` only).

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
