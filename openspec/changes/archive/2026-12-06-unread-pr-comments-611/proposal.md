# Proposal: unread-pr-comments-611
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:14b9d5854488

## Track

`quick`: it adds no Requirement (one scenario and one clarifying phrase on the existing `model-review` Requirement *Owner decision after the third rejecting review*), touches one capability, adds no exported surface (no command, flag, file or setting), and touches no gate file, boot path or durability path (`internal/state/forge.go`, `internal/state/state.go` and tests only).

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. A failed or short read of a pull request's comments keeps what the last full read found** (recommended). When a sync cannot read a pull request's comments, or reads fewer than the forge says it has, the board keeps that pull request's review record, its `REQUEST CHANGES` records and its `review-rounds-continue:` count from the cache, and keeps its record and handoff links. So a timeout on a pull request with three rejections no longer lets the next review round run without your decision. The other option marks the pull request "comments unread" and stops every review request on it until a sync reads them; that turns a passing timeout into a stop on a pull request with no rejections at all.
- **D2. The first read of a pull request is not covered** (recommended). If the very first sync that sees the pull request's comments fails, there is nothing cached to keep, and the request proceeds as today; the coordinator's own three-round count still stops it. The other option is D1's alternative for that case only.

## Why

#611, from the 2026-12-03 whole-repository review (traced, not run): on GitHub a failed `gh pr view --json comments` returns before the comments are stored (`internal/state/forge.go:768-771`); on Gitea a short paged read stores the partial list (`forge.go:399-400`); the tea fallback reads no pull request comments. `MergeForgeCards` (`state.go:2010`) then replaces the cached card whole, dropping its rejections, and `roundsStop` (`cmd/ateam/reviewlaunch.go:407`) sees fewer than three.

## What Changes

1. `forge.go`: each pull request comments read (GitHub, Gitea paged and unpaged, tea) marks the card `CommentsUnread` when it fails or comes back short.
2. `state.go` `MergeForgeCards`: for a pull request card marked so, copy the review record, rejections, continue count and the two links from the cached card.
3. Tests for each forge path and the merge; a scenario on the `model-review` Requirement.

## Scope & Non-Goals

- **In-bounds:** the two files above, their tests, this change's spec delta.
- **Non-goals:** `roundsStop` itself and its stderr; issue comment reads, which already set `CommentsUnread`; pull requests with no local worktree, whose comments are not read by design (#295).

## Definition of Done

- A reproduction test for GitHub and for Gitea in which a sync whose comments read fails or is short keeps three cached rejections, each shown able to fail by `task mutate:check` (`detection`).
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
