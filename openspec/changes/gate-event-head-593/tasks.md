# Tasks: gate-event-head-593

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 `scripts/gate-files.sh <pr> [<head-sha>]` (premise `scripts/gate-files.sh:76-103`): validate the sha shape; reread `pulls/<n>` on the `retry` waits while its `head.sha` differs, then exit 2 naming both; every verdict line names the head. Accept: `gatefiles_test.go` cases for a stale head (exit 2, never `ok`), a head that catches up on the second read (verdict), and a malformed sha (exit 2), on GitHub and Gitea.
- [ ] 2.2 `ateam review gate [--awaiting] [--head <sha>] <pr>` (premise `internal/review/gatecmd/gatecmd.go:47-57`, `internal/review/gate.go:374`, `:412`): `GateOptions.Head`; `awaiting` and `review` reread on `gateRetryWaits` while `pull.Head` differs, then return unavailable. Accept: `TestGate` cases on both forges: stale head exits 2 from the probe and the check; matching head unchanged.
- [ ] 2.3 Workflows (premise `.github/workflows/gate-files.yml:42-46`, `merge-check.yml:64,110` and Gitea twins): pass `github.event.pull_request.head.sha`. Accept: `gatefiles_test.go` workflow-content assertions updated on both forges.
- [ ] 2.4 Developer contract and template (premise `.agents/contracts/developer.md`, `internal/bootstrap/review.go:37`): `scripts/gate-files.sh <pr> <pushed sha>`. Accept: `coordinator_test.go` strings and `ateam doctor --check` green.
- [ ] 2.5 `task mutate:check` dropping the head comparison in `gate.go` against 2.2's test, and the `cp` + SHA-256 mutation of the script against 2.1's test. Accept: `detection` both.
- [ ] 2.6 `task verify`, `ateam doctor --check`, `ateam bench --selftest` green.

## 3. Close

- [ ] 3.1 Archive this change after the approving review record.
