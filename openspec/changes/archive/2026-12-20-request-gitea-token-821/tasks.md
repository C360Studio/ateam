# Tasks: request-gitea-token-821

## 1. Approval

- [x] 1.1 Revised `proposal.md` and spec delta approved. The owner approved sha256:39c825b98727 on 2026-12-20; merging `main` then showed that #819's *The stop does not depend on the cache* contradicts this change's *Forge choice that cannot be read*. [Approved by the judge](https://github.com/C360Studio/ateam/pull/822#issuecomment-7891152691) at sha256:f601e569d12b.

## 2. Implementation

Line numbers are at the merge of `main` 07a8892. Starts only after 1.1 and when the coordinator says so.

- [x] 2.1 `main` at 07a8892 honors `ATEAM_FORGE` over the host name, and `forgeRoot` (`internal/review/forge.go:168`) refuses github.com after name conversion. Run through `review request` with a recording transport: `ATEAM_FORGE=github` over a gitea-named origin, with and without `GITEA_URL`, and github.com written with a final dot, U+3002 and U+FF61, make no Gitea or github.com request; an internationalized Gitea host is read.
- [x] 2.2 `internal/state`: a function that loads the settings (an error stops) and the state (an I/O error stops), runs `refreshForgeConfig` (`internal/state/state.go:2811`) on that in-memory state with the detection `refreshLocal` uses (`:2674`), and returns the active forge and whether a list chose it (`ForgesConfigured` afterwards). It saves nothing and scans nothing. Accept: literal table over committed, saved, restored and mixed lists, a leftover copy of a removed list, a forge only remembered from a sync, a missing and a damaged cache; the state file's bytes are unchanged.
- [x] 2.3 `cmd/ateam/reviewlaunch.go`: a new `requestForgeConfig` returns the list's forge when one chose it, address, owner and repository together, else `gatecmd.Forge`'s. On Gitea it sets `gatecmd.Token`. `readPullBody` (`:145`), `readRounds` (`:154`) and `requestForge` (`:422`) all take it in place of `gatecmd.Forge`. Nothing is written for a saved list emptied in the board: only that board, removed by #807, could empty one. Accept: 2.5.
- [x] 2.4 `docs/adoption.md`: the `forges` row (`:329`) says `ateam review request` reads the listed repository on Gitea while the merge check reads origin's; the token order after `:246` names the request. The rejected promise left with the merge.
- [x] 2.5 Tests in `cmd/ateam/reviewtoken_test.go`: `TestReviewRequestGiteaToken` comes back from 1b3f08e, now covering both reads. `TestReviewRequestForgeChoice` becomes a table of which host and path was read, every request recorded and the listed and origin targets answering with different heads, so a right answer from the wrong repository fails. Rows, each with and without `--implementer`:
  - committed, saved, restored and mixed lists against another host, another repository on one server, another port and base path, and against `GITEA_URL`;
  - a list naming only GitHub, read through a fake `gh`, with no Gitea request; `gh`'s arguments unchanged for a GitHub checkout, listed or not;
  - `ATEAM_FORGE=github` with a Gitea-only list, and with both providers;
  - an invalid settings file, a state file that cannot be opened, a listed `http:` address: exit 2, no request;
  - a damaged and a missing state file: the same read, with the token;
  - github.com spelled with ideographic and full-width dots, from origin, `GITEA_URL` and a list: no request; an internationalized Gitea host: read with the token;
  - no row for a saved list emptied in the board: it can no longer be made;
  - a public repository with no token; a redirect; no token in output, errors, launch command or stored state.
  - fake servers' shared data behind an atomic or a mutex; new tests run with `-race -count=20`.

  `cmd/ateam/reviewrounds_test.go`, rows a prototype of 2.3 changed: "settings do not parse" and "cache cannot be opened" expect the stop; "gitea, settings and origin differ" expects the listed repository; "two addresses" lists the literal loopback address, since the reader refuses `http://localhost`; "settings name the old server" and "server moved" expect the listed server to be the one read.
- [x] 2.6 Generated-checks decision, mutants of the selection, the token and each stop, the rejected rounds' environments replayed on the built binary with dummy tokens, `task verify`, `ateam doctor --check`; evidence recorded here. The pull request body and invariant comment are rewritten to the new rule.

Evidence for 2.6:

- Generated checks: not used. The choice is a small finite table (list committed, saved, restored, copied, absent; provider; origin), with no round trip and no order-dependent history, so `TestListedForge` (22 rows) and `TestReviewRequestForgeChoice` (38 rows, each with and without `--implementer` and a token) list it.
- On `main`'s `reviewlaunch.go` the new and changed rows fail where the request read another target or sent no token.
- `ateam mutate -expect-text want`, 15 mutants, all `detection`: each of the three callers back on `gatecmd.Forge`, the list's error ignored, no token, origin's repository with the list's address, the token only with or only without a list, GitHub's token order, settings or cache errors ignored, a remembered forge taken as a list, no detection, the committed list dropped, the state saved.
- `-race -count=20` on `TestListedForge`, `TestReviewRequestForgeChoice`, `TestReviewRequestGiteaToken` and `TestReviewRequestReadsRoundsFromThePullRequest`: no failure, no race.
- Built binary, dummy token, two logging loopback servers, both argument forms: #821's case sends the token on both reads; round 1's makes no Gitea request; round 2's committed and saved lists are read at the listed server only and the dotted github.com is refused; round 3's two spellings are refused and its damaged cache is recovered and read at `GITEA_URL`.
- Review round 4: the request chose its repository three times, against *Resolve once per request* in `design.md`. `reviewRequest` now calls `requestForgeConfig` once, through `chooseAndReadPull`, and hands that value to `readPullBody`, `readRounds` and `recordRequest`; `requestForge` is gone. `TestReviewRequestChoosesItsForgeOnce` (50 cases: committed list, saved list or origin replaced while the pull request is served) fails in all 50 on e678f60. 11 mutants, all `detection`: a second choice for the rounds, for the stored provider or for both, a wrong stored provider on either path, the token on one read only, and five of the choice itself. `-race -count=20` again on it, `TestReviewRequestRecordsRequest` and the three request tests above: no failure, no race. The record's reproduction on the built binary: both reads at the first repository, exit 2.
- Not run: a live private Gitea.

No task changes a gate file.

## 3. Close

- [x] 3.1 Approved at 7bb204a ([record](https://github.com/C360Studio/ateam/pull/822#issuecomment-7892074322)). `main` had not moved from 07a8892; both MODIFIED Requirements were checked against its text. Archived in this document-only commit.
