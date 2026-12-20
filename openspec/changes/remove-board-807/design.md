# Design: remove-board-807

## Context

Opened in this run at `b98bd1f`. To find what the board alone reaches, the server was deleted in a scratch copy, which built, and `deadcode ./cmd/ateam` was compared before and after.

- `cmd/ateam/main.go:89` dispatches `serve` to `runServe` (`:882`); `cmd/ateam/serve.go` holds its helpers. `cmd/ateam` is the only importer of `internal/web`.
- `internal/web/server.go:100-126` registers 16 API routes, two of them webhooks, and the static files. `ui/`, `internal/web` and the `serve` files are about 15,300 tracked lines in 67 files.
- 51 functions become unreachable: all of `internal/state/forgefiles.go`; `sessions.go`; `ApproveEdits` (`approval.go:232`); `ScanWorktreeChanges` (`openspec.go:500`); `ListWorktrees` (`state.go:3175`); `prGateFiles` (`gates.go:93`); and the token counting in `internal/usage` (`tokens.go`, most of `transcripts.go`, part of `codex.go`). #808 starts using `claudeProjectsDir`, so that one stays.
- `deadcode` does not report exported `State` methods. By search, only the board calls `UpsertCard` (`state.go:1877`), `MoveCard` (`:2767`), `UpsertForge` (`:2982`) and `RemoveForge` (`:3011`).
- Cached facts with no reader but the board: `rulings` and `gate_approved_sha` (`state.go:616-617`, filled at `forge.go:247-248`), and `openspec_specs` (`state.go:692`, filled at `:2827` by parsing every spec on each refresh). Only the board's card form ever wrote `hold_reason` (`:605`) and a card's `spec`.
- A sync keeps cards it did not read when they were made by hand (`state.go:2183`), and about 80 lines (`:1923-2004`) recognise sample cards an early release put on the board. No forge card needs either: a forge card always names its forge (`forge.go:886`).
- `internal/usage/usage.go:19` keeps a reading for 60 seconds. `ateam usage` is one process per reading, so without the server the cache is never hit.
- `ui/` also serves two things that stay. `ui/scripts/testspec.test.js` tests `internal/testspec/vitest.mjs`, run by `test:spec` (`Taskfile.yml:78`) and pinned in `cmd/ateam/testspec_test.go:56`. `internal/testspec/check_test.go:238,268,328,478` and `diff_test.go:99` link to `ui/node_modules` for TypeScript.
- `.github/workflows/ci.yml:52,73-86,114,120` and the same lines in `.gitea/workflows/ci.yml` install `ui`, run the board journeys, and install Chromium for the `Adoption` job through `ui`. `scripts/adoption-check.sh:184` installs Chromium itself, without Linux system libraries.
- `internal/bootstrap/bootstrap.go:1326-1377` finds running servers for `doctor` (`main.go:796,831`).

## Goals / Non-Goals

**Goals:** no server, no UI toolchain, no code left behind that only they used; nothing else behaves differently. **Non-goals:** as in `proposal.md`.

## Decisions

**D1. What `ateam serve` says afterwards.** (a) *Recommended:* nothing special: the existing unknown-command path, exit 1 with the help text, which lists `usage` and `state`. No cost. (b) A message naming the replacements: a few lines and a test, to be removed later, for a command with no known caller. Adopter seam: a script that starts the server fails loudly; doing nothing is safe for everyone else.

**D2. Code only the board reached.** (a) *Recommended:* delete it in this change, with its tests, and delete the 60-second reading cache. Blast radius: `internal/state` and `internal/usage`, no exported surface outside this module. It forecloses reusing the forge file writer or token counting without recovering them from git. (b) Leave it: about 1,500 lines whose tests keep running for no caller, and a later reader must prove them dead again. Adopter seam: none.

**D3. Cached facts only the board showed.** (a) *Recommended:* stop collecting `rulings`, `gate_approved_sha` and `openspec_specs`, and delete `hold_reason` and `spec` from cards. The comments read stays, because review rounds, review records and decisions use it. (b) Keep them in the JSON of `ateam state status`, `ateam state board` and MCP `board`: agents pay for text no skill reads. Adopter seam: a script reading those fields finds them gone; the release note says so.

**D4. The forge chosen in the board.** `.ateam/state.json` can hold it (`forges_configured`, and `board_forges` while a committed list is in force). (a) *Recommended:* keep reading it and delete only the writers. It is replaced by committing `forges` in `.agents/ateam.json`, or cleared by deleting the cache. (b) Ignore it: a checkout whose origin differs would start syncing another repository, with no message. Adopter seam: doing nothing keeps today's forge. `.ateam/repos.json` is no longer read and can be deleted.

Hand-made cards are settled, not a choice (owner, 2026-12-20, quoted in `proposal.md`): loading the cache keeps only cards whose forge is GitHub or Gitea, in place of the sample-card filter, and a sync keeps, of the cards it did not read, only the other forge's and the merged or closed pull requests #612 keeps. No message, migration or test for them.

**D5. Where the scanner's tests live.** (a) *Recommended:* `internal/testspec/vitest.test.js`, with `vitest` and `typescript` in the root `package.json`, which CI and contributors already install for OpenSpec. `test:spec` runs `vitest run --dir internal/testspec`, so copies under `.worktrees/` are not collected. The Go tests link to the root `node_modules`. (b) A package in `internal/testspec/`: a second lock file and install step. (c) Rewrite them in Go around `node`: about 300 lines rewritten with nothing gained. Adopter seam: ateam contributors run `npm ci` once, at the root, instead of twice.

**D6. Chromium for the `Adoption` job.** (a) *Recommended:* `npx --yes playwright@<version> install --with-deps chromium`, with the version read from the `sveltekit` fixture's `package.json`, so it cannot drift from what the fixture runs. (b) Write the version into both workflows: three places to update. (c) `npm ci` inside the fixture first: it leaves `node_modules` in a tree the check promises not to modify.

**D7. `doctor`'s server check.** (a) *Recommended:* remove it and the `running_serve_pids` field. (b) Keep it for one release to catch an old server still running: it only ever warned about two or more, so it would not catch the one that matters.

**D8. Spec deltas over a change in flight.** (a) *Recommended:* #808 has merged; *Usage command* is now written on `main`. *Dual-forge GitHub and Gitea state sync* is written on #814's delta at `8d0e99d`. After #814 lands the deltas are rebuilt from `main`, and the owner is asked to approve that digest. (b) Write on today's `main`: certain to change after #814 merges. The others are written on `main`. *Durable shared state* and *Approval digest* each lose a board scenario, which a MODIFIED block cannot do, so each is removed and added under a new name, as #565 and #347 did.

**D9. Files left in existing checkouts.** (a) *Recommended:* drop the `ui/` and `internal/web/dist` lines from `.gitignore`; leftover build output then shows as untracked, and `task verify` fails on it until `ui/` and `internal/web/` are deleted. (b) Keep the lines: about 60 MB of packages and build output stays in every checkout unseen. Adopter seam: contributors to ateam only. The scanners' skip lists keep both paths, because adopters' repositories may have them.

## Risks / Trade-offs

- A caller the search could not see (a private Gitea webhook, another machine) stops working. The webhook sender sees a refused connection; cards still update at the next sync.
- Deleting tests can hide lost coverage. Task 2.3 lists every deleted test that covered code which stays, and moves it.
- `Adoption` on Gitea was proved once and by hand, so the changed Chromium step runs on GitHub only; the two workflow files keep the same steps.

## Migration Plan

Release note, v0.7.0, breaking: `ateam serve`, the board and the endpoints `/api/webhooks/github` and `/api/webhooks/gitea` are removed. Before upgrading, stop any running server and delete webhooks that point at it; `ATEAM_WEBHOOK_SECRET`, `ATEAM_ALLOW_UNSIGNED_WEBHOOKS` and `ATEAM_API_TOKEN` are no longer read. Use `ateam usage`, `ateam state next`, `ateam state pickup` and `ateam state board`. Cards made by hand on the board are dropped. Going back is installing the previous release.

## Open Questions

None beyond the decisions above.
