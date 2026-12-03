# Tasks: gate-event-head-593

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design (re-approval after the D5 ruling on PR #628).
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [x] 2.1 `scripts/gate-files.sh <pr> [<head-sha>]` (premise `scripts/gate-files.sh:76-103`): validate the sha shape; reread `pulls/<n>` on the `retry` waits while its `head.sha` differs, then exit 2 naming both; every verdict line names the head. Accept: `gatefiles_test.go` cases for a stale head (exit 2, never `ok`), a head that catches up on the second read (verdict), and a malformed sha (exit 2), on GitHub and Gitea.
- [ ] 2.2 `ateam review gate` (premise `internal/review/gatecmd/gatecmd.go:28,56`, `internal/review/gate.go:374`, `:412`): drop `--head`; under Actions on a pull-request event read `pull_request.head.sha` from `GITHUB_EVENT_PATH` into `GateOptions.Head` (unset, unreadable or malformed exits 2); `awaiting` and `review` reread on `gateRetryWaits` while `pull.Head` differs, then return unavailable. Accept: `TestGateEventHead` on both forges; `gatecmd` tests for a payload head, a missing path, an unreadable file and a malformed head.
- [ ] 2.3 Workflows (premise `.github/workflows/gate-files.yml:42-46` and its Gitea twin): pass `github.event.pull_request.head.sha`; revert the `merge-check.yml` and `merge-check.sh` edits on both forges. Accept: `gatefiles_test.go` and `mergecheck_test.go` workflow-content assertions.
- [x] 2.4 Developer contract and template (premise `.agents/contracts/developer.md`, `internal/bootstrap/review.go:37`): `scripts/gate-files.sh <pr> <pushed sha>`. Accept: `coordinator_test.go` strings and `ateam doctor --check` green.
- [ ] 2.5 `task mutate:check` dropping the head comparison in `gate.go` against 2.2's test, and the `cp` + SHA-256 mutation of the script against 2.1's test. Accept: `detection` both.
- [ ] 2.6 `task verify`, `ateam doctor --check`, `ateam bench --selftest` green.

## 3. Close

- [ ] 3.1 Archive this change after the approving review record.
