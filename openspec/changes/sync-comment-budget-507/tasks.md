# Tasks: sync-comment-budget-507

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Raise the comment-call cap (premise: `internal/state/forge.go:682` sets `ghCommentTimeout = 2500 * time.Millisecond`; `ghCommentBudget` (`forge.go:688-694`) returns `min(time.Until(deadline)/2, ghCommentTimeout)`; pickup syncs each forge under 10 s (`internal/state/state.go:2678`)). Accept: under a 10 s deadline the budget is between 4.9 and 5 s; a fake `gh` whose comments call sleeps 3 s under a 10 s deadline yields an open issue with its `Depends on:` read and `CommentsUnread` false; `task mutate:check` detection with the cap set back to 2.5 s.
- [ ] 2.2 `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
