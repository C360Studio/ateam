# Proposal: sync-comment-budget-778
Approved-by:

## Track

`quick`: no design trigger applies. The change retunes two timeouts in `internal/state`, adds no Requirement (the harness spec already allows a bounded sync with a comment-free fallback), no exported surface or setting, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The issue-comments read gets half of whatever time its caller allows, with no fixed 5 s ceiling** (recommended). `ateam state sync` runs under 20 s, so the read gets 10 s instead of 5 s: on SemEngine, whose read took 4.0 to 5.9 s for 103 issues, `next` names the queued issue instead of `none (dependencies unread)`. A call with no deadline gets 10 s. Cost: when the forge hangs, `sync` falls back without comments after 10 s instead of 5 s. Alternative: keep a ceiling and only raise it (for example to 10 s); this is the same today but one more constant to outgrow.
- **`pickup`, `next` and `queue-check` give each forge 20 s, not 10 s, when they refresh a cache older than 30 s** (recommended). Their comment read then also gets 10 s, so a coordinator that runs `next` on a stale cache does not hit the same flake. Cost: on a hung forge those commands wait up to about 20 s instead of 10 s before using the cache. Alternative: keep 10 s and fix only `sync`; the coordinator's `sync` then `next` sequence works, a stale `next` or `pickup` still flakes on SemEngine.

## Why

#778: on SemEngine `ateam state sync` hit the 5 s comment limit in one of eight runs, every open issue was marked comments-unread, and `next` printed `none (dependencies unread)`, which stops a coordinator. #507 raised the limit from 2.5 s to 5 s; the repository grew into it.

## What Changes

1. `internal/state/forge.go`: `ghCommentBudget` returns half the parent deadline, uncapped; `ghCommentTimeout` (no deadline) becomes 10 s; the `// shortcut:` names the next upgrade.
2. `internal/state/state.go`: `RefreshWithBestEffortSync`'s per-forge timeout becomes 20 s (decision 2).
3. Tests in `internal/state/forge_test.go` for the new budget and a 6 s comments call under `sync`'s 20 s deadline.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** a paged GraphQL read, a setting in `.agents/ateam.json`, keeping the last good read of an unchanged issue (named in the `// shortcut:` as the upgrade when 10 s is reached), and the Gitea path, which pages per issue under its own limits (not measured here).

## Definition of Done

- A fake `gh` whose comments call takes 6 s is read in full under `sync`'s 20 s deadline and under the best-effort refresh, and a mutation restoring the 5 s cap fails that test.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
