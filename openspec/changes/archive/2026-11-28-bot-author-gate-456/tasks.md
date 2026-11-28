# Tasks: bot-author-gate-456

## 1. Approval

- [x] 1.1 Owner approves the proposal and design (`Approved-by: Coby Leuschke (2026-11-28) sha256:e45b565ff32f`).

## 2. Implementation

- [x] 2.1 Merge `main` (c7fa529, `e2a5de0`) once PR #500 (#455) has landed, keeping its lines at the three bot sites (premise: #500 rewrites `internal/review/gate.go:565-600` and keeps `!pull.Bot` at its `:571,590,619`). Accept: `go test ./internal/review/` green on the merge.
- [x] 2.2 `reviewLines` replaces the three `!pull.Bot` tests with `checkImpl := !pull.Bot || len(impl) > 0` (D1; premise: `gate.go:565,576,600` on main). Accept: bot author, `implemented-by: claude (opus, high)`, `reviewed-by: claude (haiku, low)`, tiers policy: a strength finding; with `cross_provider: true`, the different-agent finding instead (strength runs only with no other finding, `gate.go:600`); bot author with `implemented-by: claude` and no group: the model finding.
- [x] 2.3 Under a policy, a bot pull request with no `implemented-by:` line prints `strength: skipped: …` and no finding (D2; premise: `g.say` at `gate.go` `strength`). Accept: the line is printed and the findings count is 0; a person's pull request with no line still fails as today.
- [x] 2.4 In-process `TestGateBotAuthor` (`internal/review/gate_test.go`, beside #455's `TestGateEveryImplementingAgent`) over bot or not, line or none, policy or none, `cross_provider` on or off, citing the ADDED Requirement; the existing `bot author` table case (`gate_test.go:634`) still passes. Each new branch `detection` under `task mutate:check`. Generated checks: not used; the inputs are four booleans, enumerated in the table. Also an end-to-end #456 reproduction in `TestMergeCheckReview` (`internal/bootstrap/mergecheck_test.go`).
- [x] 2.5 Spec delta ADDED *Bot-authored pull requests* (`model-review`); `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so; ask the owner for `gate-change-approved` on the live head last.
