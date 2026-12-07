# Tasks: cleanup-476

## 1. Approval

- [x] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 Delete `IsHandoffStale` (premise: `internal/state/state.go:1172`, no caller), `HasNonHeadDriftHandoffStaleness` (`:1208`, no caller; `HasNonHeadDriftHandoffStalenessFor` stays, used by `hook.go:253` and `state.go:1286`) and `ResolveActiveAgent` (`:810`, called only from `state_test.go:1081-1096`, which moves to `ResolveActiveAgentForSession(dir, ..., "", ...)`). Accept: `go build ./...` and `go vet ./...` clean; the five resolution cases still pass.
- [x] 2.2 `internal/hook/hook.go:99`: the `Handle` comment names the subprocesses session-start runs (`ps`, and `lsof` on darwin; premise `internal/state/state.go:298`). Accept: comment matches code.
- [x] 2.3 `TestScanHoldsSpecExamples`: literal documents from the *OpenSpec queue and stray Hold detection* scenarios (open task with a hold, done task with a hold, a wont-do task with a hold, stray hold below the first `## ` heading, hold above the first heading, a continuation line, a dedented paragraph ending the task) with literal expected hold counts and stray-hold errors. `FuzzScanHoldsMarkdown`'s doc comment calls `oracleTasksMarkdown` a consistency model that shares `taskLineRe` (premise `prop_fuzz_test.go:58-82`). Accept: a mutant that stops ending a task at a dedented line shows `detection` in the new test.
- [x] 2.4 `TestMergeForgeCardsSyncRules`: literal before/batch/after tables for the *Dual-forge GitHub and Gitea state sync* prune/keep rules (legacy demo card pruned, local `ATEAM-*` card kept, other-forge card kept, same-forge card absent from the batch pruned, cached hold reason kept when the batch has none). `TestPropMergeForgeCardsHistory`'s doc comment says its model restates the rules and checks consistency (premise `prop_fuzz_test.go:271-273, 314-356`). Accept: a mutant keeping same-forge stale cards shows `detection`.
- [x] 2.5 D2: remove `formatFiveFieldPrompt` (`ui/src/lib/board.ts:261`) and its test (`board.test.ts:83-97`); apply the spec delta. Accept: `task ui:check`, `task ui:test`, `task test:spec` green.
- [x] 2.6 D3: `sameCommitSHA` drops its `head` special case and `cardPRNumber` reads only `GH-PR-`, `GT-PR-`, `PR-` ids, as `SameCommitSHA`/`cardPRNumber` in `internal/state/state.go:489-517` do (premise `board.ts:349-364`). A literal table test covers both, including `HEAD` vs `headab`, `GH-12` (issue id, 0) and `GH-PR-7` (7). Accept: the table fails on the old helpers.
- [x] 2.7 `task verify` and `ateam doctor --check` green; evidence recorded here. Gate files: under D1 this change touches none.
- [ ] 2.8 Archive the change after the approving review record.

## 3. Review round 1 (REQUEST CHANGES, R1)

- [x] 3.1 R1 ([record](https://github.com/C360Studio/ateam/pull/683#issuecomment-7483575257)): `cardPRNumber` (`ui/src/lib/board.ts`) returns a `bigint` parsed exactly from the ID and accepts only `1..9223372036854775807`, as Go's `strconv.Atoi` on a 64-bit `int` does; `formatPRLabel` and `selectDoneBranchPR` use it unchanged. Sibling: `extractPRRef` parsed a type-`pr` card's ID with its own `Number` of any trailing digits; it now calls `cardPRNumber`. Accept: literal boundary rows (safe-integer edge, adjacent large IDs, Go-int edge and overflow, signed and zero forms, all three prefixes) and a `buildOpsItems` test of label, `prNumber` and ordering pass, and fail on the reviewed code.

### Evidence

- 1.1: judged under hold-my-beer by codex (gpt-6-astra, medium), run judge-476-1796649440, at sha256:df9826ae0394 ([ruling](https://github.com/C360Studio/ateam/pull/683#issuecomment-7483268413)); committed in 701b766.
- 2.1: `go build ./...` and `go vet` clean; `TestPerAgentBranchHandoffSlots` keeps its five resolution cases on `ResolveActiveAgentForSession(..., "", ...)`, whose comment now carries the precedence list. `HandoffStaleReasons` stays (three callers).
- 2.2: the comment now says session-start runs `ps`, and `lsof` on darwin, through `inspectClientMCP` (`hook.go:417` → `bootstrap.InspectClientMCPProcesses`, `bootstrap.go:1545` `ps`, `:1561` `lsof`), once per session in the ateam checkout.
- 2.3: `TestParseTasksMarkdownSpecExamples` (`internal/state/literal_rules_test.go`), eleven literal documents with hand-read hold and stray line numbers. Mutant (a dedented line no longer ends a task, `openspec.go:299`) → `detection` (`stray holds = [], want [4]`); `openspec.go` SHA-256 `e619bd75…60e0` unchanged.
- 2.4: `TestMergeForgeCardsSyncRules`, a literal GitHub sync then an empty Gitea sync. Mutant (every non-empty provider counts as other forge, `state.go:2063`) → `detection` (`want 5 cards`); `state.go` SHA-256 `ae690f8c…a5df` unchanged.
- 2.3/2.4 Decision: generated checks kept as they were (`FuzzScanHoldsMarkdown`, `TestPropMergeForgeCardsHistory`), now described as consistency checks; the new tests are deterministic examples, one per rule branch the scenarios name (open, done, wont-do, stray, above heading, inline, blank, dedent, nested, next task, CRLF; demo, local, other forge, stale same forge, hold kept, hold replaced, new card), so each rule fails on its own row.
- 2.5: `formatFiveFieldPrompt` and its test removed; the spec delta drops the clause and is applied to `openspec/specs/harness/spec.md` at archive.
- 2.6: `sameCommitSHA` and `cardPRNumber` follow Go, including the judge's remark: an explicit positive `number` wins, otherwise only a `GH-PR-`/`GT-PR-`/`PR-` id with a positive `strconv.Atoi`-shaped number counts. The literal table fails on the old helpers, each alone (`cp` + SHA-256 `07160576…092a` restored): old `sameCommitSHA` → `HEAD vs headab: expected false to be true`; old `cardPRNumber` → `GH-PR-7 number=0: expected +0 to be 7`.
- 2.7: `task verify` exit 0 on a clean tree at 8be2abe; `ateam doctor --check` (built from 8be2abe) exit 0, with two environment warnings (installed hook binary is build 59afa83; one shared forge token).
- Not covered: the board's merge-status rendering in a browser; `isPRCard` already matched Go and is unchanged.
- 3.1: the table's 18 ID rows equal Go's results, computed by a scratch program running the `GH-PR-`/`GT-PR-`/`PR-` loop with `strconv.Atoi` (not committed). `cp` + SHA-256 `9beee022…8bdd` restored after each: mutant "range check dropped" → `detection` (`GH-PR-9223372036854775808 … expected 9223372036854775808n to be 0n`; `Merged via PR #9223372036854775808`); mutant "the reviewed `Number` parse" → `detection` (`PR-9007199254740993 … expected 9007199254740992n`; `Merged via PR #9007199254740992`). Explicit `number` values arrive as JSON numbers, so one above 2^53 is already rounded by `JSON.parse`; R1 leaves that transport out of scope, and the review did too.
