# Tasks: review-launch-327

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1, D3: add `ReviewRequests` (`review_requests`, one entry per forge and PR: PR, sha, reviewer run, host, return_to, requester branch, reviewer session, time) to `State` (premise `internal/state/state.go:646`), with an upsert that replaces the PR's entry and drops entries whose cached card is done. Accept: literal-value test of replace and drop; mutation keeping two entries per PR gives `detection`.
- [ ] 2.2 D2, D4: record from `reviewRequest` after `spec.Launch` becomes `printed` or `executed` and after a same-session `rereview` (premise `cmd/ateam/reviewlaunch.go:237,262-266,353`) via `state.Update`; on error warn `ateam review: request launched but not recorded: <err>` and keep the exit code; `// shortcut:` naming D3 (b). Accept: tests for printed, executed, same-session (records), dry-run, manual, launch exit 1 (no record), unwritable `.ateam` (warns, exit 0); mutation recording on dry-run gives `detection`.
- [ ] 2.3 D5: in `writePickupWorktrees` (premise `internal/state/state.go:3573`, `3727`), collect requests from this cache and each other worktree's cache in the same read as the handoff slots; print `    review requested: ...` under the PR's worktree line, hidden when the cached record sha matches or the card is done, `, head moved` when the head differs. Accept: literal-line tests for another worktree's request, record landed, done card, head moved, no request (byte-identical); mutation dropping the record check gives `detection`; `ateam doctor` hook latency under budget.
- [ ] 2.4 Wording: spec delta, the pickup line in `docs/` beside the review record line; generated-check decision recorded; `task verify` and `ateam doctor --check` green; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
