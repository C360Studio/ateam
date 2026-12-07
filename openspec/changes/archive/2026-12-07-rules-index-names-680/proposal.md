# Proposal: rules-index-names-680
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:42e50496fa10

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. `task verify` also fails when the rules index names a test function that does not exist** (recommended). A `Test`, `Fuzz` or `Example` name in backticks in the enforcement column must be declared as `func <Name>(` in a `_test.go` file in the same directory as the path named before it in that cell, so a renamed or deleted test fails this repository's unit tests and names the row. A test moved to another file of the same package still passes. The other option keeps file-only checking and adds "test function names are not checked" to the rule text in `AGENTS.md` and `.agents/rules-index.md`; two stale names in the index today would then stay.
- **D2. The two stale names are corrected, not removed** (recommended). `TestBeforePromptInjectsLadder` becomes `TestBeforePromptInjectsLadderOnlyOnModeSwitch` (`internal/hook/hook_test.go:19`), and `TestAgentSetupParitySensitivity`, which no commit ever declared, becomes `TestInitRepoAndParitySensitivity` (`internal/bootstrap/parity_test.go:33`). The other option deletes both names from their rows.

## Why

#680, filed from the v0.4.16 handoff: PR #673 (#619 option 2) checks that each test file the index names exists, and left function names unchecked (its D2). Its own evidence found two cited names that no file declares, so the gap is live, not hypothetical.

## What Changes

1. `internal/bootstrap/rulesindex_test.go`: the existing scan of the enforcement cell also collects backticked `Test`/`Fuzz`/`Example` names, pairs each with the nearest backticked path before it in the cell, and fails, naming the row, when no `_test.go` file in that path's directory declares it, or when no path precedes it. The sensitivity test gains rows for a declared name, a renamed one, a name declared only in another directory, and a name with no path before it.
2. `.agents/rules-index.md`: the two names in D2. No rule text changes; `AGENTS.md` is untouched.
3. Spec delta: the existing scenario *The rules index names only existing test files* gains one `AND` line.

## Scope & Non-Goals

- **In-bounds:** the files above and this change's spec delta.
- **Non-goals:** Vitest and Rust test names, Taskfile target names (`fmt:check`) and other non-test identifiers in the column; `ateam doctor` and the index `ateam init` writes for adopters; row-count parity and `TestGateFileListParity`, all unchanged.

## Track

`quick`: it adds one `AND` line to an existing scenario in one capability, adds no exported surface reachable from an adopting repository, and touches no boot path, durability or ack behaviour, gate file or `design_paths` glob. The test runs under the existing `test:unit` target.

## Definition of Done

- The test passes on the corrected index and failed on the base index naming both stale functions. Mutation checks (cp + SHA-256 on a copy of the index, `task mutate:check` on the scanner) give `detection` for a renamed name, a name looked up repository-wide instead of in the path's directory, and a name with no path before it.
- `task verify` and `ateam doctor --check` are green.
