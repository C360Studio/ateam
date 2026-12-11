# Tasks: sync-comment-budget-778

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Give the GitHub open-issues comment read two thirds of the remaining deadline, at most 10 s (10 s with no deadline), leaving `ghCommentBudget` for the PR comment reads (premise: `internal/state/forge.go:669` uses `ghCommentBudget`, half capped at 5 s; `cmd/ateam/main.go:558` runs `sync` under 20 s; `internal/state/state.go:2877` refreshes each forge under 10 s). Accept: the budget is 10 s under 20 s, about 6.7 s under 10 s, and 10 s with no deadline.
- [ ] 2.2 Tests: a 6 s fake `gh` comments read through `ateam state sync`'s 20 s deadline and through a stale `RefreshWithBestEffortSync` keeps the comment-only `Depends on:` line in both; a hung comments read reaches the comment-free fallback within the parent deadline. Accept: restoring the 5 s cap fails the 6 s tests (`task mutate:check`).
- [ ] 2.3 `task verify` and `ateam doctor --check` green; evidence and the generated-checks decision recorded here.

## 3. Close

- [ ] 3.1 After the approving review record, archive this change in a document-only commit.
