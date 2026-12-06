# Tasks: rules-index-test-files-619

## 1. Approval

- [x] 1.1 Owner approves the proposal: judged under hold-my-beer by codex (gpt-6-astra, medium) at sha256:75ec17362df1, D1-D3 as recommended (PR #673 ruling comment 7463196345).

## 2. Implementation

- [x] 2.1 D1, D2: add `internal/bootstrap/rulesindex_test.go` (premise: `.agents/rules-index.md` names 16 distinct `_test.go` paths in backticks, and `parseRuleSectionCounts` in `internal/bootstrap/bootstrap.go` counts rows only). Accept: it passes at the base; a copy of the index naming `internal/state/missing_test.go` fails, naming that path and its row; a copy with no test file fails; each mutation gives `detection`.
- [x] 2.2 D3: name the new test in the parity row of `.agents/rules-index.md` (premise: section 2, first row, `TestAgentSetupParity, TestAgentSetupParitySensitivity`). Fix the shortcut row's stale `internal/state/shortcut_test.go` to `internal/state/state_test.go` (premise: `TestScanShortcuts` is at `internal/state/state_test.go:79`; no `shortcut_test.go` exists). Accept: `TestAgentSetupParity` still passes, the row count is unchanged, and the new test passes.
- [x] 2.3 `task verify` and `ateam doctor --check` green; evidence and byte counts recorded here. Gate files: this change will touch none.
  Evidence at `699b53c`: `task verify` exit 0 on a clean tree; `ateam doctor --check` (`go run ./cmd/ateam`) exit 0. At the base the new test failed with `.agents/rules-index.md line 10: internal/state/shortcut_test.go does not exist`, and after the row fix it passes. Mutations (cp + SHA-256, file hashes unchanged after restoring), each `detection`: index row renamed to `internal/state/missing_test.go` (TestRulesIndexNamesExistingTestFiles, "does not exist" at lines 10 and 32); every `_test.go` in the index renamed `_x.go` ("names no test file in its enforcement column"); scanning the whole row instead of the last cell (TestRulesIndexMissingTestFilesSensitivity, "named = 5, want 4"). A first try at the last mutant, which dropped `last`, did not build (`invalid`) and was replaced. Generated checks: not used. The input is one fixed Markdown file, and the sensitivity fixture covers a path in the rule cell, prose outside a table, an existing and a missing Go file, and an existing and a missing Vitest file in one cell. Bytes: `.agents/rules-index.md` 12,249 -> 12,328 (+79: the new test named in the parity row; the corrected path is 3 bytes shorter). Not checked under D2: the index names two test functions that no file declares, `TestAgentSetupParitySensitivity` and `TestBeforePromptInjectsLadder` (follow-up).

## 3. Close

- [x] 3.1 After the approving review record (codex APPROVE at `8290f72`, https://github.com/C360Studio/ateam/pull/673#issuecomment-7463449769): apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
