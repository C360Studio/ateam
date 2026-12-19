# Tasks: request-live-819

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md`. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

Starts only after #814 (PR #816) and #807 (PR #817) have merged and the coordinator says so.

- [ ] 2.1 Reader in `internal/state` (premise: `latestReview` and `reviewRounds` in `internal/state/forge.go` parse comments already; `gatecmd.Forge` gives `readPullBody` its `review.ForgeConfig`). Input: that config, the PR number, the policy for `Canonical`. GitHub: `gh api --paginate repos/{owner}/{repo}/issues/<n>/comments?per_page=100` with `gh`'s own login, as `review.ReadPullBody` runs it, never `--repo` and never `gh pr view`, whose choice of repository differs. Gitea: one GET without redirects, sending `cfg.Token` when set; an `X-Total-Count` other than the number of comments is an error. Accept: tests for two pages printed one after the other, a failed read, `null`, empty output, an object, and on Gitea a 500, `null` and a short answer.
- [ ] 2.2 Use it in `reviewRequest` (premise: `cmd/ateam/reviewlaunch.go` calls `roundsStop(cachedCard(...))` before any read, and `rereview` and `previousReviewer` call `cachedRecord`). Read once, after `readPullBody`; stop, re-review and the recorded reviewer use that one result; the stop names the live head. Remove `cachedCard` and `cachedRecord`. `rereview` says `no review record on the pull request` in place of the sync advice. Accept: existing request tests pass with the reader substituted; one table test covers each row of #819's table, the four cases it says a fix must not break, and a target change whose sync fails for origin and settings, moved to another repository and to a renamed one's new name.
- [ ] 2.3 Drop what nothing reads any more: after #807, look for readers of the cached `Rejections` and `RoundsContinue` (`internal/state`); with none left, remove both fields, their merge in `MergeForgeCards` and their tests, else correct their comment. `Review` stays: pickup reads it.
- [ ] 2.4 `docs/daily-use.md` step 11: the request reads the pull request, not the last sync, and what a failed read does.
- [ ] 2.5 Mutation checks on each new rule, the generated-checks decision, `task verify` and `ateam doctor --check`; evidence recorded here, with the 39 scratch cases replayed on the built binary and one live request timed.

No task changes a gate file.

## 3. Close

- [ ] 3.1 After merging `main`, rebuild the spec delta from `main`'s current Requirements. After the approving review record, archive this change in a document-only commit.
