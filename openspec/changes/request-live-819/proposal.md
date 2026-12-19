# Proposal: request-live-819
Approved-by: cglusky (2026-12-19) sha256:db231f6e22c6

## Track

`quick`: no design trigger applies. It changes two existing Requirements of one capability (model-review), adds no Requirement, setting, flag, command or surface an adopting repository can reach, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Asking for a review round reads the rejections, the "one more round" line and the earlier review record from the pull request itself, each time** (recommended). Today it uses what the last sync stored on this machine, looked up by pull request number only, so a pull request of another repository with the same number can stop a round or send it to the wrong reviewer. The new read goes to the same repository as the description and head commit the request already reads, so nothing has to work out which repository the stored copy came from. Alternative: keep the stored copy and compare repositories; two versions of that let a fourth round through in cases that work today.
- **When that read fails or comes back incomplete, nothing is launched** (recommended). The command says why and can be run again. It does not fall back to the stored copy, which may be another repository's. This is stricter in one case: today, with nothing stored, such a request launches without any check. The merge check reads the same comments, so a repository where this read always fails could not merge anyway. Alternative: launch with a warning; the limit would then fail open.
- **The limit now counts for every pull request, at once** (follows from the first). Today it misses a third rejection posted since the last sync, and any pull request whose branch is not checked out on this machine. Those rounds will now stop and wait for you, as the rule already says. Alternative: none without keeping the stored copy.
- **Each request costs one more forge read** (recommended): about 0.35 seconds on this repository (0.5 to 0.85 seconds in all), one GitHub call per 100 comments, one call in all on Gitea. A preview costs the same. Alternative: none; the check needs current data.

## Why

#819 lists 24 cases. I ran a prototype of this against all of them, and against the four ways a change of repository followed by a failed sync can happen, with the approved #814 behaviour in place. **It holds in every case.** The [full table](https://github.com/C360Studio/ateam/issues/819#issuecomment-7873741913) is on the issue. The ones that decided it:

| Case | Today | With #814 alone | Prototype |
| --- | --- | --- | --- |
| Origin or settings name another repository | wrong stop, wrong record | wrong until a refresh | launches, record not used |
| Fork checkout; no origin; repository renamed; Gitea at two addresses | stops | stops | stops, record used |
| Renamed, checkout moved to the new name, sync fails | stops | **launches** | stops, record used |
| Stored state cannot be opened | **launches** | **launches** | stops, record used |

## What Changes

1. `internal/state`: one function reads a pull request's comments from the forge the request already resolved and returns the newest record, the rejections and the continue count, with the parsing the sync uses. On GitHub it asks `gh` for `{owner}/{repo}`, as the description read does. On Gitea it checks the answer against the total Gitea reports.
2. `cmd/ateam/reviewlaunch.go`: the request calls it after reading the pull request. The lookups in the stored state go.
3. `docs/daily-use.md` step 11, and the spec delta.

The prototype was about 100 lines added and 35 removed.

## Scope & Non-Goals

- **Non-goals:** the merge check; what pickup shows, which stays the last sync's; which repository the request reads, unchanged (`gh`'s choice on GitHub, origin on Gitea); retrying the new read; `ateam review request` against a private Gitea repository, which already fails today because its description read sends no token (found while testing, reported separately).

## Definition of Done

- A test covers each case in #819's table and the failed-sync cases; each fails on today's code where today is wrong, and mutants of each new rule are killed.
- A failed, empty, malformed or short read exits 2, names the reason and launches nothing, on both forges.
- The 39 scratch cases replayed on the built binary; `task verify` and `ateam doctor --check` green; change archived per the Close rule.
