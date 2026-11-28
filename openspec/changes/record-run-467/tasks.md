# Tasks: record-run-467

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Merge `main` once PR #500 (#455), PR #501 (#456) and PR #502 (#457) land (premise: all edit `internal/review/gate.go`; #457 edits `record`). Accept: `go test ./internal/review/` green on each merge.
- [ ] 2.2 `gateIsDoc` and `statusIsDoc` exclude `.claude/skills/review-pr/` (D1; premise: `gate.go:768`, `commitstatus.go:648`); wording in `.agents/protocol.md` § 4, `.agents/rules-index.md:41`, `templates.go:714,716`. Accept: a PR changing only that file is code on both forges; `ateam doctor --check` green.
- [ ] 2.3 `reviewLines` returns the description's reviewed-by run; `record` compares it with the chosen record's run under a policy (D2, D3; premise: `gate.go:605,684`). Accept: the #467 reproduction and a run-less record fail on both forges naming both runs; a case- and space-folded match passes; no-policy worlds unchanged.
- [ ] 2.4 Tests citing the ADDED Requirement in `internal/review/gate_test.go`, `internal/state` and `internal/bootstrap/mergecheck_test.go` (policy fixtures gain a run); each new branch `detection` under `task mutate:check`.
- [ ] 2.5 Reviewer contract text (`internal/bootstrap/review.go:61`, regenerated `.agents/contracts/reviewer.md`); `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: merge `main`, archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so; ask the owner for `gate-change-approved` on the live head last.
