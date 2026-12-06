# Tasks: rules-index-test-files-619

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1, D2: add `internal/bootstrap/rulesindex_test.go` (premise: `.agents/rules-index.md` names 16 distinct `_test.go` paths in backticks, and `parseRuleSectionCounts` in `internal/bootstrap/bootstrap.go` counts rows only). Accept: it passes at the base; a copy of the index naming `internal/state/missing_test.go` fails, naming that path and its row; a copy with no test file fails; each mutation gives `detection`.
- [ ] 2.2 D3: name the new test in the parity row of `.agents/rules-index.md` (premise: section 2, first row, `TestAgentSetupParity, TestAgentSetupParitySensitivity`). Fix the shortcut row's stale `internal/state/shortcut_test.go` to `internal/state/state_test.go` (premise: `TestScanShortcuts` is at `internal/state/state_test.go:79`; no `shortcut_test.go` exists). Accept: `TestAgentSetupParity` still passes, the row count is unchanged, and the new test passes.
- [ ] 2.3 `task verify` and `ateam doctor --check` green; evidence and byte counts recorded here. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
