# Tasks: rules-index-names-680

## 1. Approval

- [x] 1.1 Owner approves the proposal: judged under hold-my-beer by codex (gpt-6-astra, medium) at sha256:42e50496fa10, D1-D2 as recommended (PR #700 ruling comment 7484173361).

## 2. Implementation

- [x] 2.1 D1: extend `rulesIndexMissingTestFiles` in `internal/bootstrap/rulesindex_test.go` to check backticked `Test`/`Fuzz`/`Example` names against `func <Name>(` in the `_test.go` files of the directory of the nearest preceding backticked path in the same cell (premise: the index cites 35 distinct names; 33 are declared, row 28 cites `TestGateGitea` after `internal/review/gate.go`, declared in `internal/review/gate_test.go`). Accept: it fails at the base on the two names in 2.2 and passes after; the sensitivity test covers a declared name, a missing one, one declared only in another directory and one with no path before it; mutations give `detection`.
- [x] 2.2 D2: in `.agents/rules-index.md`, `TestBeforePromptInjectsLadder` -> `TestBeforePromptInjectsLadderOnlyOnModeSwitch` and `TestAgentSetupParitySensitivity` -> `TestInitRepoAndParitySensitivity`. Accept: row count unchanged, `TestAgentSetupParity` passes.
- [x] 2.3 `task verify` and `ateam doctor --check` green; evidence recorded here. Gate files: this change will touch none.
  Evidence at `ec3328d`: `task verify` exit 0 on a clean tree (after `task ui:install` in the new worktree); `ateam doctor --check` (`go run ./cmd/ateam`) exit 0. Before 2.2 the extended test failed with exactly `line 9: TestBeforePromptInjectsLadder is not declared in a _test.go file in internal/hook` and `line 21: TestAgentSetupParitySensitivity is not declared in a _test.go file in internal/bootstrap`, and after 2.2 it passes. Mutations (cp + SHA-256 on the test file, since `ateam mutate` refuses `_test.go`; hash `66643afc…` unchanged after restoring), each `detection` in TestRulesIndexMissingTestFilesSensitivity with only the expected line changed: lookup over every `_test.go` in the repository instead of the path's directory (drops `TestElsewhere`); prefix match without `\(` (drops `TestScan`); no-path names accepted (drops the line 6 entry); names read from the whole row instead of the last cell (adds `TestInRuleCell`). Index copy (cp + SHA-256, hash `a52ca97a…` unchanged after restoring) citing `TestRunOutcome` for `TestRunOutcomes`: `detection` in TestRulesIndexNamesExistingTestFiles (`line 11: TestRunOutcome is not declared in a _test.go file in internal/mutate`). Generated checks: not used; the input is one fixed Markdown file, and the fixture covers a declared name, a renamed one, a strict prefix of a declared one, one declared only in another directory, one with no path before it, one after a non-test source path (`internal/review/gate.go`, `TestGateGitea`), and names in the rule cell and in prose, which are ignored. Bytes: `.agents/rules-index.md` 9,542 -> 9,559 (+17).

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
