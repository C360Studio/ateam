# Proposal: sync-comment-budget-778
Approved-by:
Judged-by: codex (gpt-6.2-astra, medium) sha256:9dc7368e1756

## Track

`quick`: no design trigger applies. The change retunes how one GitHub read shares its existing deadline in `internal/state`, adds no Requirement (the harness spec already allows a bounded sync with a comment-free fallback), no exported surface or setting, and touches no gate file, boot path or durability path. The sync and refresh deadlines stay as they are.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The GitHub open-issues comment read gets two thirds of the time its caller has left, at most 10 s; every deadline and every other read keeps its current bound** (recommended). `ateam state sync` (20 s) gives the read 10 s, and the stale-cache refresh in `pickup`, `next` and `queue-check` (10 s per forge, unchanged) gives it about 6.7 s, so SemEngine's measured 4.0 to 5.9 s read completes under both and `next` names the queued issue instead of `none (dependencies unread)`. The other third (at least 3.3 s) stays for the existing comment-free fallback, which takes about 0.7 s. The open-PR review-record reads keep half the deadline, at most 5 s. Cost: when GitHub hangs, the read falls back after 10 s instead of 5 s under `sync`, and after about 6.7 s instead of 5 s under the refresh, still inside each caller's deadline. Alternative: half the deadline with no cap; `sync` gets 10 s but the refresh still gets 5 s and the flake stays there.

## Why

#778: on SemEngine `ateam state sync` hit the 5 s comment limit in one of eight runs, every open issue was marked comments-unread, and `next` printed `none (dependencies unread)`, which stops a coordinator. #507 raised the limit from 2.5 s to 5 s; the repository grew into it. A judge ruled No on an earlier version that also doubled the 10 s per-forge refresh deadline, which the harness scenario *Open work is never capped* fixes and which applies to Gitea too.

## What Changes

1. `internal/state/forge.go`: a budget for the open-issues comment read of two thirds of the remaining deadline, at most 10 s (10 s with no deadline); `ghCommentBudget` stays for the PR comment reads; the `// shortcut:` names the next upgrade.
2. Tests in `internal/state/forge_test.go`: the budget arithmetic; a 6 s fake `gh` comments read through explicit sync (20 s) and through a stale best-effort refresh (10 s per forge), asserting the comment-only `Depends on:` survives both; a hung read reaching the fallback within the parent deadline.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** any sync or refresh deadline, the PR comment reads' bound, a paged read, a setting in `.agents/ateam.json`, keeping the last good read of an unchanged issue (named in the `// shortcut:` as the upgrade when the read nears 10 s), and the Gitea path, which pages per issue under its own limits (not measured here).

## Definition of Done

- The three tests above pass, and a mutation restoring the 5 s cap fails the 6 s read tests.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
