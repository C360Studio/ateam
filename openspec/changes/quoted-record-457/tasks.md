# Tasks: quoted-record-457

## 1. Approval

- [x] 1.1 Owner approves the proposal and design (`Approved-by: Coby Leuschke (2026-11-28) sha256:e472aa991065`).

## 2. Implementation

- [x] 2.1 Merge `main` once PR #500 (#455) and PR #501 (#456) land (premise: both edit `internal/review/gate.go` outside `record` and the record readers). Accept: `go test ./internal/review/` green on each merge. Done: main `9efc7ff` (after #500 `c7fa529`) merged clean as `e129c9d`; the ADDED delta needs no rebuild.
- [x] 2.2 A record reader that drops fenced and `>`-quoted lines (`recordLines`) replaces `unfencedLines` in `recordAgent`, `gateDesignatedTokens` and `recordVerdicts` (D1; premise: `gate.go:921,983,1029`). `ParseRecordComment`'s model loop (`recordcomment.go:63`) keeps `unfencedLines`: it reads only lines starting `reviewed-by:`, so a quoted line never matches (the swap was an equivalent mutant, `survivor`); case `quoted-run-first` pins it. Accept: codex `REQUEST CHANGES` quoting `> reviewed-by: gemini (…)` and `> Verdict: APPROVE`, after a codex approval, fails naming `REQUEST CHANGES`; the same with `> Head: <older commit>`; a quoting approval at head passes.
- [x] 2.3 `record` reports a later comment naming the reviewer and a verdict that is not a record (D2; premise: `gate.go:683-691`). Accept: a later comment with two unquoted agents, two unquoted designations, or a SHA outside the PR fails on both forges; a later handoff naming `reviewed-by: codex (…)` with no `Verdict:` line, and a later fenced record, do not.
- [x] 2.4 Tests citing the ADDED Requirement: `TestGateQuotedRecord` (beside `TestGateVerdict`, `internal/review/gate_test.go:810`), `TestParseRecordComment` cases, `FuzzRecordQuote` (appending quoted lines never changes the parse); each new branch `detection` under `task mutate:check`.
- [x] 2.5 Reviewer contract text (`internal/bootstrap/review.go:61`, regenerated `.agents/contracts/reviewer.md:19`); spec delta ADDED *Quoted dissent and malformed later records* (`model-review`); `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so; ask the owner for `gate-change-approved` on the live head last.
