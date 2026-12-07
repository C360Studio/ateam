# Tasks: feature-freeze-705

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Judge contract (premise: `.agents/contracts/judge.md:7` lets a judge place an unplaced issue in any milestone; `ateam init` ships the same file through `judgeContract` in `internal/bootstrap/embedded.go`). Accept: the sentence in proposal § What Changes 1 follows "On milestone scope or order, edit …".
- [ ] 2.2 `internal/bootstrap/coordinator_test.go` `TestInitShipsJudgeContract`: the sentence's literal; mutation removing it from `.agents/contracts/judge.md` (cp + SHA-256, non-destructive) shown as `detection`.
- [ ] 2.3 `task verify`, `ateam doctor --check`; quote `scripts/gate-files.sh <pr> <sha>` in the handoff. Touches no gate file.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
