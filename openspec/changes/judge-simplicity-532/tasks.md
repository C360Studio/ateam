# Tasks: judge-simplicity-532

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Judge contract (premise `.agents/contracts/judge.md:5`, `internal/bootstrap/templates.go:384`): after the paragraph that records a ruling, the simplicity paragraph per D1–D5 in both copies. Accept: `TestInitShipsJudgeContract` asserts its literals in the generated contract and keeps the repository copy equal.
- [ ] 2.2 `task mutate:check` on 2.1 (drop the paragraph from the template); `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 Archive this change after the approving review record.
