# Tasks: required-checks-wait-557

## 1. Approval

- [x] 1.1 Judge approves the proposal under hold_my_beer at sha256:a76c569e285a.

## 2. Implementation

- [x] 2.1 Developer contract names the wait (premise: `.agents/contracts/developer.md:11` says "While one is still running, wait for it" with no command; its copy is `developerContract`, `internal/bootstrap/review.go:27`, kept equal by parity). Accept: the sentence in both copies.
- [x] 2.2 Shipped-text literal in `TestInitShipsReviewOnGreenChecks` (`internal/bootstrap/coordinator_test.go:164`); mutation of the template string shown as `detection`. Spec delta applied; `task verify`, `ateam doctor --check`, `ateam bench --selftest`.
  Evidence at `a856664`: `task verify` exit 0; `ateam doctor --check` exit 0; `ateam bench --selftest` exit 0 (`ui-datepicker` reports `passed: false` on unchanged `main` too); `scripts/gate-files.sh 560` printed `gate-files: ok: pull request #560 touches no gate file`. Mutation (`ateam mutate`, overlay on `internal/bootstrap/review.go`): dropping `--required` → `detection`; `Never wait on every check` → `Wait on every check` → `detection`. The spec delta is applied to `openspec/specs/harness/spec.md` at archive (task 3.1).

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
