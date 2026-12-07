# Tasks: rules-index-names-680

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1: extend `rulesIndexMissingTestFiles` in `internal/bootstrap/rulesindex_test.go` to check backticked `Test`/`Fuzz`/`Example` names against `func <Name>(` in the `_test.go` files of the directory of the nearest preceding backticked path in the same cell (premise: the index cites 35 distinct names; 33 are declared, row 28 cites `TestGateGitea` after `internal/review/gate.go`, declared in `internal/review/gate_test.go`). Accept: it fails at the base on the two names in 2.2 and passes after; the sensitivity test covers a declared name, a missing one, one declared only in another directory and one with no path before it; mutations give `detection`.
- [ ] 2.2 D2: in `.agents/rules-index.md`, `TestBeforePromptInjectsLadder` -> `TestBeforePromptInjectsLadderOnlyOnModeSwitch` and `TestAgentSetupParitySensitivity` -> `TestInitRepoAndParitySensitivity`. Accept: row count unchanged, `TestAgentSetupParity` passes.
- [ ] 2.3 `task verify` and `ateam doctor --check` green; evidence recorded here. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
