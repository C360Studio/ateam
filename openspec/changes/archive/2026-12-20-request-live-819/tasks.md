# Tasks: request-live-819

## 1. Approval

- [x] 1.1 Owner approves `proposal.md`.

## 2. Implementation

Starts only after #814 (PR #816) and #807 (PR #817) have merged and the coordinator says so.

- [x] 2.1 Reader in `internal/state` (premise: `latestReview` and `reviewRounds` in `internal/state/forge.go` parse comments already; `gatecmd.Forge` gives `readPullBody` its `review.ForgeConfig`). Input: that config, the PR number, the policy for `Canonical`. GitHub: `gh api --paginate repos/{owner}/{repo}/issues/<n>/comments?per_page=100` with `gh`'s own login, as `review.ReadPullBody` runs it, never `--repo` and never `gh pr view`, whose choice of repository differs. Gitea: one GET without redirects, sending `cfg.Token` when set; an `X-Total-Count` other than the number of comments is an error. Accept: tests for two pages printed one after the other, a failed read, `null`, empty output, an object, and on Gitea a 500, `null` and a short answer.
- [x] 2.2 Use it in `reviewRequest` (premise: `cmd/ateam/reviewlaunch.go` calls `roundsStop(cachedCard(...))` before any read, and `rereview` and `previousReviewer` call `cachedRecord`). Read once, after `readPullBody`; stop, re-review and the recorded reviewer use that one result; the stop names the live head. Remove `cachedCard` and `cachedRecord`. `rereview` says `no review record on the pull request` in place of the sync advice. Accept: existing request tests pass with the reader substituted; one table test covers each row of #819's table, the four cases it says a fix must not break, and a target change whose sync fails for origin and settings, moved to another repository and to a renamed one's new name.
- [x] 2.3 Drop what nothing reads any more: after #807, look for readers of the cached `Rejections` and `RoundsContinue` (`internal/state`); with none left, remove both fields, their merge in `MergeForgeCards` and their tests, else correct their comment. `Review` stays: pickup reads it.
- [x] 2.4 `docs/daily-use.md` step 11: the request reads the pull request, not the last sync, and what a failed read does.
- [x] 2.5 Mutation checks on each new rule, the generated-checks decision, `task verify` and `ateam doctor --check`; evidence recorded here, with the 39 scratch cases replayed on the built binary and one live request timed.

Evidence (2026-12-20, on `main` at 82f3a5f, which holds #814, #807, #823 and #825):

- 2.1: the forge comes from `gatecmd.Forge`; #821 (PR #822) lands later and changes where its token comes from. After merging #823 the Gitea read goes through `giteaTarget`, so a github.com address is refused before anything is sent; `TestGiteaSendsRefuseGitHubAddress` covers it and a mutant without the check is detected. After review round 1 one parser, `parseComments`, serves both forges and refuses a null list, a null entry, an entry with no body and anything after the last list; a present Gitea total that is not the number of comments is an error.
- 2.2: `TestReviewRequestReadsRoundsFromThePullRequest` runs the real reads against a fake `gh` and a Gitea server, 44 rows, two with an explicit `ATEAM_FORGE`, with three records and with one. On `main`'s code 52 of its 87 subtests fail; here all pass.
- 2.3: nothing else read the cached `Rejections` and `RoundsContinue`, so both are gone; the #611 tests now check the record that pickup shows.
- 2.5: 26 mutants of the new rules, 26 detections. Generated checks are not used: the inputs are a few discrete answers and repository layouts, each listed, with no law or history between them. The 39 scratch cases on the built binary give the results of the table on the issue, all 39; a private Gitea repository exits 2 there too, which is #821. One live request: about 1.0 s against 0.6 s on `main` (three runs each).

No task changes a gate file.

## 3. Close

- [x] 3.1 Approved at 64b5963 in review round 2. `main` had not moved since the last merge and both Requirements are unchanged there, so the spec delta stands; this commit, which touches only documents, archives the change.
