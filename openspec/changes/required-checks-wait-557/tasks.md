# Tasks: required-checks-wait-557

## 1. Approval

- [x] 1.1 Judge approves the proposal under hold_my_beer at sha256:a76c569e285a.

## 2. Implementation

- [ ] 2.1 Developer contract names the wait (premise: `.agents/contracts/developer.md:11` says "While one is still running, wait for it" with no command; its copy is `developerContract`, `internal/bootstrap/review.go:27`, kept equal by parity). Accept: the sentence in both copies.
- [ ] 2.2 Shipped-text literal in `TestInitShipsReviewOnGreenChecks` (`internal/bootstrap/coordinator_test.go:164`); mutation of the template string shown as `detection`. Spec delta applied; `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
