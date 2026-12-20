# Proposal: target-cards-814
Approved-by:
Judged-by: codex (gpt-6.3-astra, medium) sha256:aadea78e3601

## Track

`design`: after three review rejections the judge ordered an outside design read before more code ([ruling](https://github.com/C360Studio/ateam/pull/816#issuecomment-7874435243)); it is `design.md`, whose last section is a second read after round 5. One capability (harness), no new Requirement, setting, flag, command or gate file.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **When a checkout is pointed at another repository, ateam forgets the issues and pull requests it cached from the previous one, at the next command that refreshes its state** (recommended). Everything that reads them after that is right at once: clean-up, pickup with its list of open review requests, handoffs and the board. If the new repository cannot be read, they show nothing and "never synced" instead of the old repository's work. Pointing the checkout back means one fresh sync. Holds and decision summaries cached on those items go too, as do merged pull requests too old for a sync to list, so a worktree on one of those is kept rather than cleaned up. The cached review rounds go as well: after a change of repository, also when origin or the settings move to a renamed repository's new name, the three-round review limit does not hold until the first sync that works; today the old rounds stay until then. Alternative: keep the old items and have each of the nine readers skip them; nothing is lost on switching back, but it is more code, and a reader added later can forget to skip.
- **A linked worktree's own cache counts only when it was read from the repository the main checkout is set to** (recommended). Today a worktree still set to the old repository can tell the main checkout that its branch is merged. Alternative: ignore linked worktrees' caches; simpler, but pickup would lose the fresher pull request labels it shows today.
- **Removing a forge from the settings counts as a switch** (recommended), so moving the committed settings from GitHub to Gitea is covered. One side effect: cards from a one-off sync of a forge that is not in the settings last only until the next refresh; today they stay and are never updated. Alternative: keep cards of removed forges; then clean-up still removes worktrees on their word.
- **A checkout with no committed forge list whose git origin moves from GitHub to Gitea, or back, keeps following both, as today** (settled: the owner chose this on 2026-12-19, [answer](https://github.com/C360Studio/ateam/pull/816#issuecomment-7872929066); follow-up #818). ateam treats that as two forges in use and keeps reading the old one, so a merge there still counts. It affects only people who change host without a committed list; naming one forge in the committed settings ends it. Alternative: follow only the new origin; a small change, but it would also drop the second forge of anyone who uses two without listing them.
- **Clean-up asks git again about the exact commit it is about to remove** (recommended). Today it trusts an answer stored at the last refresh. If you or an agent commit while clean-up is reading the forge, it can remove that new commit unmerged; the current `main` already does this for a branch that never had a pull request. With this, a branch goes only when its pull request was merged at that very commit, or git finds that commit in your local default branch at that moment; otherwise it stays, with a reason clean-up already prints. You run the same command; it makes a few quick local git calls per branch it would remove. Two labels become more cautious: after someone commits or your default branch moves, pickup may show a finished branch as having no pull request until the next refresh, and a branch level with the default branch is kept, not removed, when no folder has the default branch checked out. Alternative: carry the two compared commits through the refresh and compare again only if one moved; fewer git calls, the same results, but more code, and each new caller must remember to check the pair.
- **This change promises nothing for cards made by hand on the board** (settled: the owner, 2026-12-20: "uhg - please stop trying to preserve a feature that is going away in the very next issue."). One effect, as on `main` today: an issue or pull request read from the forge with the same ID silently replaces such a card. The spec's words on keeping them go, and no code or test is added; #807 removes the board next.

## Why

#814 was traced by reading only. I reproduced it on `b98bd1f` in scratch repositories with a fake forge and a local origin. Each worktree held a commit that was not on `main`; its pull request was merged only in the old repository.

| Case | What `ateam state prune` did |
| --- | --- |
| Switched, sync of the new repository fails (the issue) | removed the branch worktree, deleted its remote branch, and removed the review checkout |
| Switched, sync of the new repository **succeeds** | removed the branch worktree and its remote branch, with no warning |
| Main checkout never read the old repository, but the linked worktree did | the same, with no warning |
| Settings moved from Gitea to GitHub, sync fails | removed both, as in the first case |

So the issue understates it: a successful sync does not clear the old cards, because merged pull requests of checked-out branches are kept on purpose (#612). Skipping old cards only until the next sync would leave the second case broken.

The review found that the first fix, and a field added to close round 2, still let clean-up remove a commit made during its own forge read ([round 3](https://github.com/C360Studio/ateam/pull/816#issuecomment-7874415499)).

## What Changes

1. `internal/state/state.go`: one function drops a provider's cards, milestones and sync time when the recorded target is not the configured one, using the existing `forgeTargetKey`. The local refresh and `PublishForgeRead` call it.
2. Same file: a linked worktree's cache is checked with `SyncedAtFor` against this checkout's target instead of its own.
3. `internal/state/prune.go`: before the approval line and before any removal, the fresh check above. The stored `ancestor_of_main` field goes, and the board's merged flag is worked out from the last git counts and the cards that count now.
4. The spec delta adds one scenario on forgotten cards and amends two, splitting three long steps with their wording kept, less the words on hand-made cards; in the prune Requirement it amends one scenario, adds one and splits two long steps.

A prototype outside this branch, on the current diff, keeps the new commit in all three round 3 cases and in the no-pull-request case, and passes the four cases above, the 16 cases of round 2 and the round 1 tests. Production code grows from 53 to 82 added lines without comments (75 to 111 with them), 10 of them moved: the added check costs more than the removed field saves.

## Scope & Non-Goals

- **Non-goals:** the cached pull request that `ateam review request` reads, whose number alone can match another repository's (#819, split out by the owner's [answer](https://github.com/C360Studio/ateam/pull/816#issuecomment-7873533814)); the origin that moves between GitHub and Gitea with no committed forge list (#818; run in scratch repositories, prune removes both worktrees there, with this change too), new keep reasons in clean-up, the board's code (#807), the usage text and coordinate skill (#808), the session-start hook, which shows the cache as last refreshed and removes nothing.

## Definition of Done

- In each case above prune removes nothing and prints why each worktree was kept (`no PR`; `head is not PR #<n>'s head in the forge cache`), after the sync warning when the sync failed.
- The acceptance table in `design.md` passes, and each changed rule has a mutant that a test kills.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
