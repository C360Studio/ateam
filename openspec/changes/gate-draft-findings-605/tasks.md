# Tasks: gate-draft-findings-605

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Drop the draft branch (premise `internal/review/gate.go:442-450`): findings always return a failure. Accept: `TestGate` `draft` case (`internal/review/gate_test.go:666`) asserts exit 1 with the finding and `FAIL: the review check has 1 finding(s)` on GitHub and Gitea.
- [ ] 2.2 Script-level test (premise `internal/bootstrap/mergecheck_test.go:649`): the `draft` subtest asserts failure naming the missing `reviewed-by:` line. Accept: `go test ./internal/bootstrap -run MergeCheck` green.
- [ ] 2.3 `task mutate:check` restoring the draft branch in `gate.go` against the 2.1 test. Accept: `detection`.
- [ ] 2.4 `task verify`, `ateam doctor --check`, `ateam bench --selftest` green.

## 3. Close

- [ ] 3.1 Archive this change after the approving review record.
