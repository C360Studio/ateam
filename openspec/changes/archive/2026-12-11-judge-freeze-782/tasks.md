# Tasks: judge-freeze-782

## 1. Approval

- [x] 1.1 Owner approves `proposal.md`.

## 2. Implementation

- [x] 2.1 Delete the freeze sentence from `.agents/contracts/judge.md` (premise: line 7 carries it; `ateam init` ships the file through `judgeContract` in `internal/bootstrap/embedded.go`). Accept: no shipped file contains `Under consideration`.
- [x] 2.2 Add the § 3 `review` row from proposal § What Changes 2 to `AGENTS.md` and `.agents/rules-index.md` (premise: root `AGENTS.md` is not embedded by `templates.go`; init writes `defaultAgentsMD`). Accept: `ateam doctor --check` row parity green; `AGENTS.md` under 24,000 bytes.
- [x] 2.3 `internal/bootstrap/coordinator_test.go`: drop the literal from `TestInitShipsJudgeContract`; add a test that a fresh init writes no file containing `Under consideration` and that the root `AGENTS.md` carries the row. Accept: restoring the sentence to the judge contract, and deleting the row, each fail it (cp + SHA-256, non-destructive). Generated checks: not needed, no input grammar, law or history.
- [ ] 2.4 `task verify`, `ateam doctor --check`; quote `scripts/gate-files.sh <pr> <sha>` in the handoff. Touches no gate file.

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.

## Evidence

- Mutation (cp + SHA-256, non-destructive, both restored with matching checksums): appending the freeze sentence to `.agents/contracts/judge.md` → `detection` ("init ships ateam's own milestone in …/.agents/contracts/judge.md"); deleting the `AGENTS.md` row → `detection` ("root AGENTS.md lacks ateam's freeze rule"); after-run passes.
- Generated checks: not needed; the test has no input grammar, law or history. Its oracle is the literal milestone name and the approved rule text.
