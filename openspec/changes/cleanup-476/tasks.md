# Tasks: cleanup-476

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Delete `IsHandoffStale` (premise: `internal/state/state.go:1172`, no caller), `HasNonHeadDriftHandoffStaleness` (`:1208`, no caller; `HasNonHeadDriftHandoffStalenessFor` stays, used by `hook.go:253` and `state.go:1286`) and `ResolveActiveAgent` (`:810`, called only from `state_test.go:1081-1096`, which moves to `ResolveActiveAgentForSession(dir, ..., "", ...)`). Accept: `go build ./...` and `go vet ./...` clean; the five resolution cases still pass.
- [ ] 2.2 `internal/hook/hook.go:99`: the `Handle` comment names the subprocesses session-start runs (`ps`, and `lsof` on darwin; premise `internal/state/state.go:298`). Accept: comment matches code.
- [ ] 2.3 `TestScanHoldsSpecExamples`: literal documents from the *OpenSpec queue and stray Hold detection* scenarios (open task with a hold, done task with a hold, a wont-do task with a hold, stray hold below the first `## ` heading, hold above the first heading, a continuation line, a dedented paragraph ending the task) with literal expected hold counts and stray-hold errors. `FuzzScanHoldsMarkdown`'s doc comment calls `oracleTasksMarkdown` a consistency model that shares `taskLineRe` (premise `prop_fuzz_test.go:58-82`). Accept: a mutant that stops ending a task at a dedented line shows `detection` in the new test.
- [ ] 2.4 `TestMergeForgeCardsSyncRules`: literal before/batch/after tables for the *Dual-forge GitHub and Gitea state sync* prune/keep rules (legacy demo card pruned, local `ATEAM-*` card kept, other-forge card kept, same-forge card absent from the batch pruned, cached hold reason kept when the batch has none). `TestPropMergeForgeCardsHistory`'s doc comment says its model restates the rules and checks consistency (premise `prop_fuzz_test.go:271-273, 314-356`). Accept: a mutant keeping same-forge stale cards shows `detection`.
- [ ] 2.5 D2: remove `formatFiveFieldPrompt` (`ui/src/lib/board.ts:261`) and its test (`board.test.ts:83-97`); apply the spec delta. Accept: `task ui:check`, `task ui:test`, `task test:spec` green.
- [ ] 2.6 D3: `sameCommitSHA` drops its `head` special case and `cardPRNumber` reads only `GH-PR-`, `GT-PR-`, `PR-` ids, as `SameCommitSHA`/`cardPRNumber` in `internal/state/state.go:489-517` do (premise `board.ts:349-364`). A literal table test covers both, including `HEAD` vs `headab`, `GH-12` (issue id, 0) and `GH-PR-7` (7). Accept: the table fails on the old helpers.
- [ ] 2.7 `task verify` and `ateam doctor --check` green; evidence recorded here. Gate files: under D1 this change touches none.
- [ ] 2.8 Archive the change after the approving review record.
