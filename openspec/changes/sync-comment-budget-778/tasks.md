# Tasks: sync-comment-budget-778

## 1. Approval

- [ ] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 Give the GitHub open-issues comment read two thirds of the remaining deadline, at most 10 s (10 s with no deadline), leaving `ghCommentBudget` for the PR comment reads (premise: `internal/state/forge.go:669` uses `ghCommentBudget`, half capped at 5 s; `cmd/ateam/main.go:558` runs `sync` under 20 s; `internal/state/state.go:2877` refreshes each forge under 10 s). Accept: the budget is 10 s under 20 s, about 6.7 s under 10 s, and 10 s with no deadline.
- [x] 2.2 Tests: a 6 s fake `gh` comments read through `ateam state sync`'s 20 s deadline and through a stale `RefreshWithBestEffortSync` keeps the comment-only `Depends on:` line in both; a hung comments read reaches the comment-free fallback within the parent deadline. Accept: restoring the 5 s cap fails the 6 s tests (`task mutate:check`).
  Mutation (claude, opus, medium): `ghIssueCommentBudget` returning `min(time.Until(deadline)/2, 5*time.Second)` → `detection` in `TestGitHubSyncReadsA6sCommentsCallUnderTheSyncDeadline` and `TestBestEffortRefreshReadsA6sCommentsCall` (`want issue #2 read with DependsOn [1]`); returning the whole `time.Until(deadline)` → `detection` in `TestGitHubSyncFallsBackFromAHungCommentsCallInsideTheRefreshDeadline`.
  Generated checks: not needed. One duration splits into two shares with no stated law or history; the examples cover no deadline, the 10 s refresh, the 20 s sync (cap), a 3 s PR deadline and a hung call, and each 6 s case asserts a dependency present only in the comments read.
- [x] 2.3 `task verify` and `ateam doctor --check` green; evidence and the generated-checks decision recorded here.
  Evidence at 7b779c5 (claude, opus, medium): after `npm ci --prefix ui` in the fresh worktree, `task verify` exit 0 (every step through `ui:build` and the clean-tree check; `internal/state` ok 72.8 s); `go run ./cmd/ateam doctor --check` exit 0 (warnings only: no build provenance, MCP processes older than HEAD). Generated-checks decision is under 2.2.

## 3. Close

- [ ] 3.1 After the approving review record, archive this change in a document-only commit.
