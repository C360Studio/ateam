# Tasks: gate-draft-findings-605

## 1. Approval

- [x] 1.1 Owner approves the proposal and design.

## 2. Implementation

- [x] 2.1 Drop the draft branch (premise `internal/review/gate.go:442-450`): findings always return a failure. Accept: `TestGate` `draft` case (`internal/review/gate_test.go:666`) asserts exit 1 with the finding and `FAIL: the review check has 1 finding(s)` on GitHub and Gitea. Evidence: the `switch` became one `if g.findings > 0` failure; the now-unused `gatePull.Draft` field and its two assignments (`gate_github.go`, `gate_gitea.go`) went with it; the payload's `draft` shape check stays. The `draft` case asserts exit 1, `FAIL: the review check has 1 finding(s)` and `merge-check: FAILED` on both forges.
- [x] 2.2 Script-level test (premise `internal/bootstrap/mergecheck_test.go:649`): the `draft` subtest asserts failure naming the missing `reviewed-by:` line. Accept: `go test ./internal/bootstrap -run MergeCheck` green. Evidence: the subtest uses `requireFail` with the missing-line finding and the `FAIL:` line; `go test ./internal/review/ ./internal/bootstrap/` passed.
- [x] 2.3 `task mutate:check` restoring the draft branch in `gate.go` against the 2.1 test. Accept: `detection`. Evidence: restoring the branch needs the `Draft` field in three files, which `task mutate:check` (one `-file`) cannot overlay, so `go test -overlay` ran the same non-destructive overlay by hand over `gate.go`, `gate_github.go`, `gate_gitea.go` (SHA-256 of all three unchanged after): baseline `TestGateGitea` passed; mutant failed `TestGateGitea/draft` with `github: exit 0, want 1` and `gitea: exit 0, want 1`; after-run passed. `detection`.
- [x] 2.4 `task verify`, `ateam doctor --check`, `ateam bench --selftest` green. Evidence: at the fix commit, `task verify` exit 0, `ateam doctor --check` `violations: null`, `ateam bench --selftest` exit 0.

## 3. Close

- [x] 3.1 Archive this change after the approving review record. Evidence: approving record by codex (gpt-6-astra, medium) at 374e940, no findings.
