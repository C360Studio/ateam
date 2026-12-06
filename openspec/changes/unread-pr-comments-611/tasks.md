# Tasks: unread-pr-comments-611

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Mark a pull request card whose comments read errored or came back short (premise: GitHub `forge.go:768-771` returns on a `gh pr view` error or bad JSON; Gitea `forge.go:396` stores a nil list when its unpaged read errors and `forge.go:399` discards `complete`; `fetchTeaCLICards` `forge.go:621` reads no PR comments; `mapForgeItemToCard` `forge.go:854` sets `CommentsUnread` only for issues). Accept: the card carries `CommentsUnread` in each case and not after a full read.
- [ ] 2.2 `MergeForgeCards` keeps `Review`, `ReviewURL`, `HandoffURL`, `Rejections`, `RoundsContinue` from the cached card for a pull request card marked unread (premise: `state.go:2010-2020` replaces the card keeping only `HoldReason` and `Decision`). Accept: a merge test with three cached rejections and an unread update keeps all three; a full-read update with none clears them.
- [ ] 2.3 Reproduction tests: a GitHub sync whose `gh pr view` fails and a Gitea sync whose second comments page fails, each over a cache with three rejections, leave `roundsStop` non-empty. Mutations dropping the unread mark on each forge, and dropping the carry-over in `MergeForgeCards`, each show `detection`. Generated checks: not used, with the reason recorded.
- [ ] 2.4 Spec delta applied; `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; evidence recorded here. Gate files: this change will touch none (`internal/state/` and `openspec/` only).

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
