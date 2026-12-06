# Tasks: unread-pr-comments-611

## 1. Approval

- [x] 1.1 Owner approves the proposal: judged under hold-my-beer by codex (gpt-6-astra, medium) at sha256:14b9d5854488, recommended D1 and D2, quick track confirmed (https://github.com/C360Studio/ateam/pull/649#issuecomment-7457143112).

## 2. Implementation

- [x] 2.1 Mark a pull request card whose comments read errored or came back short (premise: GitHub `forge.go:768-771` returns on a `gh pr view` error or bad JSON; Gitea `forge.go:396` stores a nil list when its unpaged read errors and `forge.go:399` discards `complete`; `fetchTeaCLICards` `forge.go:621` reads no PR comments; `mapForgeItemToCard` `forge.go:854` sets `CommentsUnread` only for issues). Accept: the card carries `CommentsUnread` in each case and not after a full read.
- [x] 2.2 `MergeForgeCards` keeps `Review`, `ReviewURL`, `HandoffURL`, `Rejections`, `RoundsContinue` from the cached card for a pull request card marked unread (premise: `state.go:2010-2020` replaces the card keeping only `HoldReason` and `Decision`). Accept: a merge test with three cached rejections and an unread update keeps all three; a full-read update with none clears them.
- [x] 2.3 Reproduction tests: a GitHub sync whose `gh pr view` fails and a Gitea sync whose second comments page fails, each over a cache with three rejections, leave `roundsStop` non-empty. Mutations dropping the unread mark on each forge, and dropping the carry-over in `MergeForgeCards`, each show `detection`. Generated checks: not used, with the reason recorded.
- [x] 2.4 Spec delta applied; `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; evidence recorded here. Gate files: this change will touch none (`internal/state/` and `openspec/` only).
  Evidence at `819cb80`: `task verify` exit 0; `ateam doctor --check` exit 0; `ateam bench --selftest` exit 0. Tests: `TestMergeForgeCardsKeepsReviewFieldsOnUnreadComments` (unread keeps all five fields, a full empty read clears them), `TestGitHubSyncUnreadPRCommentsKeepRejections` (call fails, bad JSON), `TestGiteaSyncUnreadPRCommentsKeepRejections` (page 2 errors after a one-record page 1; unpaged read errors), `TestTeaSyncKeepsCachedRejections`; each oracle is the literal three cached shas `1111111 2222222 5555555` and continue count 2, which `roundsStop` reads as `len(Rejections) >= 3`. Mutations (`ateam mutate`, overlay), all `detection`: GitHub error path drops the unread mark; Gitea paged path discards `complete`; Gitea unpaged `comments == nil` → `false`; tea line removed; `mapForgeItemToCard` restores `!isPR`; `MergeForgeCards` carry-over → `if false`. Generated checks: not used. The merge is one boolean branch over a cached and a synced card, and the examples cover both values (unread keeps, full empty read clears) on every forge read path. The spec delta is applied to `openspec/specs/model-review/spec.md` at archive (task 3.1). Accepted limitation (D2): a PR's first comments read errors with nothing cached.

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
