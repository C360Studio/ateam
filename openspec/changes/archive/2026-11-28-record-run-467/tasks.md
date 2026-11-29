# Tasks: record-run-467

## 1. Approval

- [x] 1.1 Owner approves the proposal and design.

## 2. Implementation

- [x] 2.1 Merge `main` once PR #500 (#455), PR #501 (#456) and PR #502 (#457) land (premise: all edit `internal/review/gate.go`; #457 edits `record`). Accept: `go test ./internal/review/` green on each merge.
- [x] 2.2 `gateIsDoc` and `statusIsDoc` exclude `.claude/skills/review-pr/` (D1; premise: `gate.go:768`, `commitstatus.go:648`); wording in `.agents/protocol.md` § 4, `.agents/rules-index.md:41`, `templates.go:714,716`. Accept: a PR changing only that file is code on both forges; `ateam doctor --check` green.
- [x] 2.3 `reviewLines` returns the description's reviewed-by run; `record` compares it with the chosen record's run under a policy (D2, D3; premise: `gate.go:605,684`). Accept: the #467 reproduction and a run-less record fail on both forges naming both runs; a case- and space-folded match passes; no-policy worlds unchanged.
- [x] 2.4 Tests citing the ADDED Requirement in `internal/review/gate_test.go`, `internal/state` and `internal/bootstrap/mergecheck_test.go`; each new branch `detection` under `task mutate:check`.
- [x] 2.5 Reviewer contract text (`internal/bootstrap/review.go:61`, regenerated `.agents/contracts/reviewer.md`); `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 2a. Review round 1 (REQUEST CHANGES at 6b51ef6)

- [x] 2a.1 P1: under a policy, a bot pull request with no `implemented-by:` line and `reviewed-by: codex ( , )` let a bare record pass, since no run was read and `recordRun` was skipped. Fix: in the bot branch of `reviewLines`, a `reviewed-by:` group that does not hold exactly one model, effort pair is a finding. Accept: the reviewer's case and a two-run case fail on both forges in `TestGateRecordRun`; mutant `detection`.

## 3. Close

- [x] 3.1 After the approving review record: merge `main`, archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so; ask the owner for `gate-change-approved` on the live head last.
