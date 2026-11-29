# Proposal: depends-on-comment-cap-472
Approved-by: Coby Leuschke (2026-11-29) sha256:3cc9c88c9896

## Track

`quick`: it adds no Requirement and edits no spec (*Shared computed next issue* already says `ateam state next` names nothing when the dependencies cannot be determined), touches one capability, adds no exported surface, and touches no gate file or boot path. It can only make `next` name less, never more.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **An open GitHub issue whose comment list comes back full (100) is treated as unread** (recommended). Today such an issue's 101st and later comments are dropped without a word, so a `Depends on:` line there is lost and `ateam state next` can name blocked work. After this, `next` stops at that issue with `next=none (dependencies unread)`, the same as a failed comment read, and `ateam state queue-check` reports it if it carries `status:blocked`. The cost: while an ordered issue has 100 or more comments, `next` names nothing past it until it closes or leaves the `Order:` line; an issue with exactly 100 is treated the same, since the list cannot tell 100 from more. The other option is a second call per such issue (`gh issue view <n> --json comments`, which returns every comment) to read the rest, marking it unread only when that call fails: more code and more calls inside the pickup budget, for issues this repository does not have today.
- **No spec edit.** The existing Requirement covers it; the test cites it.

## Why

#472 item 1, from the whole-repository review at `review/whole/2026-11-28-7629666`. `internal/state/forge.go:736` lists open issues with `gh issue list --json comments`, which returns at most the first 100 comments of each issue (checked with gh 2.97.0 on a public repository: `gh issue list` gives 100 for an issue where `gh issue view` gives 231), and never sets `CommentsUnread`, unlike the Gitea path (`forge.go:472-474`), which marks a short read unread.

## What Changes

1. After the open-issues-with-comments list parses, an issue with 100 or more comments gets `CommentsUnread` (`forge.go:747-750`).
2. A test beside `TestGitHubSyncWithoutCommentsMarksDependenciesUnread` (`internal/state/next_test.go`): 100 comments mark the issue unread and `next` names nothing; 99 do not.

## Scope & Non-Goals

- **In-bounds:** `internal/state/forge.go`, `internal/state/next_test.go`.
- **Non-goals:** #472 item 2, the tea CLI fallback (moved to #508); #507, the comment-call budget timeout; PR comment reads (`gh pr view --json comments` pages every comment); closed issues, which read no comments.

## Definition of Done

- The 100-comment case marks the issue unread and `next` reports `dependencies unread`; the 99-comment case reads its `Depends on:` line; the cap check shown able to fail with `task mutate:check`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
