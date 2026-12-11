# Tasks: sync-comment-budget-778

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Per decision 1, `ghCommentBudget` returns half the parent deadline with no cap and `ghCommentTimeout` is 10 s (premise: `internal/state/forge.go:637` caps at 5 s; `cmd/ateam/main.go:558` runs `sync` under 20 s). Accept: a 6 s comments call under a 20 s deadline is read with its `Depends on:` line; restoring the 5 s cap fails that test (`task mutate:check`).
- [ ] 2.2 Per decision 2, `RefreshWithBestEffortSync` gives each forge 20 s (premise: `internal/state/state.go:2877` uses 10 s). Accept: the budget test covers a 20 s per-forge deadline.
- [ ] 2.3 `task verify` and `ateam doctor --check` green; evidence and the generated-checks decision recorded here.

## 3. Close

- [ ] 3.1 After the approving review record, archive this change in a document-only commit.
