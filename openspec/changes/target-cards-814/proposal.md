# Proposal: target-cards-814
Approved-by:

## Track

`quick`: no design trigger applies. It changes scenarios of one existing Requirement in one capability (harness), adds no Requirement, setting, flag, command or exported surface, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **When a checkout is pointed at another repository, ateam forgets the issues and pull requests it cached from the previous one, at the next command that refreshes its state** (recommended). Everything that reads them is then right at once: clean-up, pickup, handoffs, review requests and the board. If the new repository cannot be read, they show nothing and "never synced" instead of the old repository's work. Pointing the checkout back means one fresh sync. Holds and decision summaries cached on those items go too, as do merged pull requests too old for a sync to list, so a worktree on one of those is kept rather than cleaned up. Alternative: keep the old items and have each of the nine readers skip them; nothing is lost on switching back, but it is more code, and a reader added later can forget to skip.
- **A linked worktree's own cache counts only when it was read from the repository the main checkout is set to** (recommended). Today a worktree still set to the old repository can tell the main checkout that its branch is merged. Alternative: ignore linked worktrees' caches; simpler, but pickup would lose the fresher pull request labels it shows today.
- **Removing a forge from the settings counts as a switch** (recommended), so moving the committed settings from GitHub to Gitea is covered. One side effect: cards from a one-off sync of a forge that is not in the settings last only until the next refresh; today they stay and are never updated. Alternative: keep cards of removed forges; then clean-up still removes worktrees on their word.
- **A checkout with no committed forge list whose git origin moves from GitHub to Gitea, or back, keeps following both, as today** (settled: the owner chose this on 2026-12-19, [answer](https://github.com/C360Studio/ateam/pull/816#issuecomment-7872929066); follow-up #818). ateam treats that as two forges in use and keeps reading the old one, so a merge there still counts. It affects only people who change host without a committed list; naming one forge in the committed settings ends it. Alternative: follow only the new origin; a small change, but it would also drop the second forge of anyone who uses two without listing them.
- **`ateam review request` uses a cached pull request only when it comes from the repository the request is read from, and stops with an error when it cannot tell** (recommended). Today a pull request with the same number in another repository can stop a round, or supply the wrong earlier review. New for the user: on GitHub one extra read before a round, when a pull request of that number is cached, to learn which repository `gh` uses; if that read fails, or the cache or settings file cannot be read, the request exits with the error and launches nothing, so run it again. A cache that does not parse is set aside and starts empty, as today. Limits: after a GitHub repository is renamed, the three-round limit does not hold while the settings, or origin when there are none, still name the old one; and when a Gitea server is named by two addresses, the limit holds but the next round starts a new reviewer instead of returning to the last one, and after a real move to another Gitea server under the same name, the old server's pull request can stop a round until the settings name the new one. Alternative: carry on without the cached pull request; nothing new can stop a request, but a failed read then lifts the limit.

## Why

#814 was traced by reading only. I reproduced it on `b98bd1f` in scratch repositories with a fake forge and a local origin. Each worktree held a commit that was not on `main`; its pull request was merged only in the old repository.

| Case | What `ateam state prune` did |
| --- | --- |
| Switched, sync of the new repository fails (the issue) | removed the branch worktree, deleted its remote branch, and removed the review checkout |
| Switched, sync of the new repository **succeeds** | removed the branch worktree and its remote branch, with no warning |
| Main checkout never read the old repository, but the linked worktree did | the same, with no warning |
| Settings moved from Gitea to GitHub, sync fails | removed both, as in the first case |

So the issue understates it: a successful sync does not clear the old cards, because merged pull requests of checked-out branches are kept on purpose (#612). Skipping old cards only until the next sync would leave the second case broken.

## What Changes

1. `internal/state/state.go`: one function drops a provider's cards, milestones and sync time when the recorded target is not the configured one, using the existing `forgeTargetKey`. The local refresh and `PublishForgeRead` call it.
2. Same file: a linked worktree's cache is checked with `SyncedAtFor` against this checkout's target instead of its own.
3. `cmd/ateam/reviewlaunch.go`, with the target check in `internal/state/state.go`: For review request, identify the repository the PR is read from. On Gitea use the target from `gatecmd.Forge`. On GitHub, when a cached card could apply, read `base.repo.full_name` with `gh api repos/{owner}/{repo}/pulls/<n>` as the review does. If the read fails or the identity is missing or invalid, report the error, exit 2 and launch nothing. Use the same checked card for the round stop and any cached review record. Use that card only if it belongs to that target and the current configured target, using the existing state target identity. Ignore a known mismatch, with one exception: on Gitea, when the two targets have the same owner and repository at different addresses, which may be one server, the card still enforces the round stop, the message names both addresses, and its review record is not used. If any other error prevents checking a potentially applicable card, report the error and stop before launch so the three-round guard cannot be bypassed.
4. The spec delta adds three scenarios and amends two. It also splits three long steps of the same Requirement, wording kept, because the check warns on them once they are copied.

A throwaway prototype of 1 and 2 was about 15 lines. With it all four cases keep both worktrees, and the existing tests of `internal/state`, `hook`, `mcpserver` and `web` pass. 3 was prototyped on top, about 80 lines, and run in 24 cases ([results](https://github.com/C360Studio/ateam/pull/816#issuecomment-7873107289)): other repositories' pull requests no longer count, matching ones still stop the round in a fork checkout and with no origin, and every failed or unusable read exits 2. It showed one gap in the rule as ruled, a Gitea server with two addresses, which the exception in 3 closes. All `cmd/ateam` tests pass once their fixtures name a repository and one fixture fails only the cache write it is about.

## Scope & Non-Goals

- **Non-goals:** the origin that moves between GitHub and Gitea with no committed forge list (#818; run in scratch repositories, prune removes both worktrees there, with this change too), new keep reasons in prune, the board's code (#807), the usage text and coordinate skill (#808), the session-start hook, which shows the cache as last refreshed and removes nothing.

## Definition of Done

- In each case above prune removes nothing and prints why each worktree was kept (`no PR`; `head is not PR #<n>'s head in the forge cache`), after the sync warning when the sync failed.
- `ateam review request` neither stops a round nor takes a record from another repository's pull request of the same number. It still stops on a matching one, also when origin is a fork or absent and `upstream` is the configured repository, and on a Gitea one that differs only in address. It exits 2 and launches nothing when the identity read fails or is unusable, or when the cache or settings cannot be read.
- Tests cover the four prune cases, each review request case above and each reader the issue lists, and kill mutants of each changed rule. Each fails on today's code except the matching caches, which guard against a regression.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
