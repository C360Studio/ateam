# Tasks: remove-board-807

Gate files this change edits: `Taskfile.yml`, `.github/workflows/ci.yml`, `.gitea/workflows/ci.yml`. No other file on the list in `scripts/gate-files.sh` is touched.

## 1. Approval

- [x] 1.1 Owner approves `proposal.md` and `design.md`. The owner's words, 2026-12-20, in the coordinator's conversation and passed on unchanged: "#807: approved at sha256:eae83448a532".

## 2. Implementation

- [x] 2.1 Merge `main` with #808 (5e7c69b) and #814 (071814b) and rebuild the deltas from it, before 1.1 is asked (premise: D8). Accept: each MODIFIED or replaced Requirement differs from `main`'s text only by this change's edits. Rerun the caller search on this machine. Done 2026-12-20: every difference is this change's or a long step split with its words kept; line premises read again; caller search found no live caller, the installed Enjoy application included.
- [x] 2.2 D5: move the scanner tests to `internal/testspec/vitest.test.js`; add `vitest` and `typescript` to the root `package.json` (premise: `Taskfile.yml:78`, `cmd/ateam/testspec_test.go:56`, `internal/testspec/check_test.go:238,268,328,478`, `diff_test.go:99`). Accept: the same number of scanner tests pass as before the move, with no `ui/node_modules` present, and breaking `vitest.mjs` fails one. Done: 15 tests before and after; dropping `skip` from the modifier list in a copy fails 2.
- [x] 2.3 Delete `ui/`, `internal/web`, `cmd/ateam/serve.go` and `serve_test.go`, and the `serve` command and help (premise: `cmd/ateam/main.go:89,133,882`). Accept: `ateam serve` exits 1 as an unknown command; a list here of deleted tests that covered surviving code, each with where it moved. Found by comparing statement coverage of the surviving packages before and after:
  - `TestParseCanonicalSpecMarkdown`: `TestParseSpecRequirements` (`internal/state/openspec_test.go`), on the parser `spec-check` still uses.
  - `TestTokensTornLastLineAndUnreadableFile`, `TestTokensUnreadableSourcesAndHugeCount`, for logs and folders that cannot be read: `TestCodexUnknownNeverFallsBack`.
  - `TestSecurityAndFailClosedProbes`, for a recorded queue scan error: `TestStateHandoffAndPickupSurviveStrayHold`.
  - Left uncovered: one error return each in `internal/review/json.go:38`, where a test would edit a gate path, and `bootstrap.go:1588` (`ps` fails); the empty-queue text.
- [x] 2.4 D2, D3, D4, D7: delete code and fields only the board used, with the keeping of hand-made cards and the sample-card filter (premise: design Context). Tests that only used a hand-made card as a fixture use a forge card; assertions that one survives go. Accept: `deadcode ./cmd/ateam` reports only what it reported at the merged base; the four `State` methods are gone; a cache file holding a forge chosen in the board still loads with it in effect; doctor's report has no `running_serve_pids`. Done; `user_name` and `user_email`, which only the board's badge read, go from the cached git facts by the same rule.
- [x] 2.5 Retarget citations in tests that stay: those of removed Requirements (premise: `internal/state/board_card_test.go`, `openspec_specs_test.go`, `worktree_changes_test.go`, `state_test.go:715,738`) and the 50 of *Durable shared state and five-field handoff*, to its new name. Accept: `task test:spec` passes.
- [x] 2.6 Gate file `Taskfile.yml`: remove the `ui:*` and `serve` tasks and their steps in `build`, `verify` and `test:spec` (premise: `Taskfile.yml:78-154`). Accept: `task build` in a fresh clone works without Node or npm; `TestVerificationRunsAttributionGate` pins the new command.
- [x] 2.7 Gate files `.github/workflows/ci.yml` and `.gitea/workflows/ci.yml`: remove the `ui` installs, cache paths, journeys and trace upload; D6 for Chromium (premise: lines 35-86 and 103-121 of each). Accept: the parity tests over both workflows pass; `Verify` and `Adoption` pass on the pull request (the run is named in the ready handoff).
- [x] 2.8 Docs: README, AGENTS.md (under 24,000 bytes), `.agents/README.md`, `.agents/protocol.md` § 2 Gate 1, the preflight skill, `docs/daily-use.md`, `adoption.md`, `brownfield.md`, `mcp.md`, `hook-flow.md`, `hosts.md`, `model-review.md`, `openspec/config.yaml`, `ateam statusline` help, and the shipped templates that repeat any of it. Accept: a search for `ateam serve`, `ui:` tasks, `/api/` routes and webhooks finds only archived changes, ADRs and adopter examples; the docs name `ateam usage` and `ateam state next`.
- [x] 2.9 `.gitignore` (D9), and the release note in the pull request description.
- [x] 2.10 `task verify`, `task adoption:check` and `ateam doctor --check` green; evidence and the generated-checks decision recorded here. At 002c306, clean tree, macOS, Node 26: `task verify` exit 0, `task adoption:check` exit 0 (four fixtures), `./bin/ateam doctor --check` exit 0. A fresh clone runs `task build` with no Node on `PATH`; `ateam serve` exits 1.
  - Decision: generated checks stay for the sync history (`TestPropMergeForgeCardsHistory`, less hand-made cards); examples suffice for the rest, which removes code.
  - Rule: a sync drops its own provider's missing cards and keeps the other forge's.
  - Inputs: sync batches from both forges in random order.
  - Run: seed 1320, 100 histories, at least 300 steps checked; every decision branch reached.
  - Mutation: `detection` for a sync that keeps its own stale cards (`TestMergeForgeCardsSyncRules`) and for a parser that reads past the listed sections (`TestParseSpecRequirements`).
  - Review round 1: a cached card counts only with the forge and the `GH-` or `GT-` ID a forge read gives it, in `Load` and in a linked worktree's cache; `detection` for dropping either check (`TestLoadKeepsOnlyCardsAForgeReadMade`, `TestLinkedCacheSuppliesItsForgesCards`).
  - Not covered: the workflow steps on Gitea.

## 3. Close

- [x] 3.1 After the approving review record, merge `main`, then archive this change in a document-only commit. Then ask the owner, in the developer session, for the gate-file yes naming the pull request and its live head. Archived with `main` at 071814b, after the approving record at 2ca8349; the yes is asked once the checks pass at the archive commit, and posted on the pull request.
