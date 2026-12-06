# Proposal: rules-index-test-files-619
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:75ec17362df1

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. `task verify` in this repository fails when the rules index names a test file that does not exist** (recommended). When a test file named in the index's enforcement column is renamed, moved or deleted, this repository's own unit tests fail and name the row. Adopting repositories see no change: the index they get from `ateam init` names commands, not test files, so `ateam doctor` is left alone. The other option also adds the check to `ateam doctor` for adopters, which adds behaviour they can reach and moves this change to the design track.
- **D2. Only test files are checked, not the test names beside them** (recommended), which is the owner's wording on #619. A test function renamed inside a file that still exists goes unnoticed. The other option also requires each named test function to be declared in the named file.
- **D3. The new test is listed in the rules index's enforcement column for the parity row, and the rule wording in `AGENTS.md` and the index is unchanged** (recommended). No instruction text grows, and the open pull requests editing `AGENTS.md` are not touched. The other option adds "and every test file it names exists" to both rows' rule text.

## Why

#619, option 2 as the owner narrowed it on 2026-12-06 (issue comment 7462923089): keep `.agents/rules-index.md` and its enforcement column, add a check that every named test file exists, and leave `TestGateFileListParity` unchanged. Today the column is checked by row count only, so a stale file name passes: the shortcut row names `internal/state/shortcut_test.go`, which does not exist; `TestScanShortcuts` is in `internal/state/state_test.go`.

## What Changes

1. New `internal/bootstrap/rulesindex_test.go`: reads this repository's `.agents/rules-index.md` and fails, naming the row, for each backticked path ending in `_test.go`, or in `.test.` or `.spec.` plus a JavaScript or TypeScript extension, that does not exist under the repository root. It also fails when the index names no test file at all, so the check cannot pass on nothing.
2. `.agents/rules-index.md`: the parity row's enforcement cell names the new test (D3), and the shortcut row names `internal/state/state_test.go`, where `TestScanShortcuts` is.
3. Spec delta: one scenario added to the harness Requirement *Agent initialization and configuration parity*.

## Scope & Non-Goals

- **In-bounds:** the files above and this change's spec delta.
- **Non-goals:** `ateam doctor` and adopter repositories (D1); test function names (D2); `TestGateFileListParity`, `parseRuleSectionCounts` and the row-count parity, all unchanged; the other #619 options.

## Track

`quick`: it adds a scenario to an existing Requirement in one capability, adds no exported surface reachable from an adopting repository, and touches no boot path, durability or ack behaviour, or gate file. The test runs under the existing `test:unit` target, so `Taskfile.yml` is untouched.

## Definition of Done

- The new test passes on the current index. A mutation check renaming one named file in a copy of the index (cp + SHA-256, non-destructive) gives `detection`, and so does an index naming no test file.
- `task verify` and `ateam doctor --check` are green. Byte counts for `.agents/rules-index.md` are reported before and after.
