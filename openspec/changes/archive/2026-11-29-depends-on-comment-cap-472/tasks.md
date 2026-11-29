# Tasks: depends-on-comment-cap-472

## 1. Approval

- [x] 1.1 Owner approves the proposal (`Approved-by: Coby Leuschke (2026-11-29) sha256:3cc9c88c9896`).

## 2. Implementation

- [x] 2.1 Mark a full comment list unread (premise: `internal/state/forge.go:736-750` sets `CommentsUnread` only when the comments call fails; `parseIssueComments` (`forge.go:354`) returns the count). Accept: an open issue whose `comments` array holds 100 entries gets `CommentsUnread` and `computeNext` returns `NextDepsUnread`; one holding 99 with `Depends on: #1` among them keeps `DependsOn [1]` and is not unread; `task mutate:check` detection for the check removed and for `>= 100` changed to `> 100`. Done: `ghListCommentCap` in `forge.go`; `TestGitHubSyncFullCommentListMarksDependenciesUnread`; `task mutate:check` detection for the check removed, `>=` to `>`, and the cap lowered to 99.
- [x] 2.2 `task verify`, `ateam doctor --check`, `ateam bench --selftest`. Done at 257e304: all exit 0.

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
