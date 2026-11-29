# Tasks: depends-on-comment-cap-472

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Mark a full comment list unread (premise: `internal/state/forge.go:736-750` sets `CommentsUnread` only when the comments call fails; `parseIssueComments` (`forge.go:354`) returns the count). Accept: an open issue whose `comments` array holds 100 entries gets `CommentsUnread` and `computeNext` returns `NextDepsUnread`; one holding 99 with `Depends on: #1` among them keeps `DependsOn [1]` and is not unread; `task mutate:check` detection for the check removed and for `>= 100` changed to `> 100`.
- [ ] 2.2 `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
