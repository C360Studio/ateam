# Proposal: sync-comment-budget-507
Approved-by: Coby Leuschke (2026-11-29) sha256:d8e2cb1a080a

## Track

`quick`: it adds no Requirement and edits no spec (*Dual-forge GitHub and Gitea state sync* already permits the comment-free fallback and names no time), touches one capability, adds no exported surface or setting, and touches no gate file or boot path (session-start reads the cache; only pickup, `state sync` and the UI call the forge).

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The open-issues-with-comments call may take up to 5 s instead of 2.5 s** (recommended). Today, on a repository whose call takes longer than 2.5 s (semengine: 2.59 and 2.61 s on 2026-11-29 for 78 open issues, 557 KB), every sync falls back and `ateam state next` prints `next: none (dependencies unread)`. After this, under pickup's and the UI's 10 s sync the call gets 5 s (half the deadline, as today) and the fallback the other 5 s; `ateam state sync` (20 s) also gets 5 s. The cost: when the call hangs, pickup waits 5 s rather than 2.5 s before the fallback; its 10 s bound is unchanged. At semengine's comment density 5 s covers about 150 open issues; past that the sync falls back as it does today. The other options: start the comment-free list alongside the comment call, so the comment call can use nearly the whole deadline (one extra API call on every sync and more code); or a team setting in `.agents/ateam.json` (new adopter-facing surface, so the design track).
- **No spec edit.** The existing Requirement covers it; the tests cite it.

## Why

#507. `ghCommentBudget` (`internal/state/forge.go:688-694`) gives the call `min(deadline/2, ghCommentTimeout)`, and `ghCommentTimeout` is 2.5 s (`forge.go:682`). Its comment (`forge.go:684-687`) sized that on this repository's 0.8 s. The same list without comments takes 0.68–0.69 s on semengine, so the fallback fits easily in the other half.

## What Changes

1. `ghCommentTimeout` becomes 5 s, with its comment updated and a `// shortcut:` naming the about-150-issue limit and when to page the call.
2. `TestGitHubCommentBudgetIsHalfTheParentDeadline` (`internal/state/forge_test.go:536`) asserts about 5 s under the 10 s deadline; a new test shows a comment call slower than 2.5 s under a 10 s deadline is read, not marked unread.

## Scope & Non-Goals

- **In-bounds:** `internal/state/forge.go`, `internal/state/forge_test.go`.
- **Non-goals:** #472 (comments past the first 100, PR #510); paging or splitting the call; PR review-record reads, which share the budget and gain the same 5 s; Gitea and tea paths.

## Definition of Done

- A comment call taking about 3 s under a 10 s deadline is read and `next` names an issue; the cap change shown able to fail with `task mutate:check` (cap back to 2.5 s).
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
