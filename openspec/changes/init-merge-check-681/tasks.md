# Tasks: init-merge-check-681

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 In `internal/bootstrap/templates.go`, the Where cell of `agentsMergeCheckRow` and `indexMergeCheckRow` cites `ateam review gate` instead of `scripts/merge-check.sh` (D1; premise: a fresh `ateam init` names `scripts/merge-check.sh` once in `AGENTS.md` and once in `.agents/rules-index.md`, counted at `65640c6`). Accept: a fresh init names no `scripts/` path but `scripts/gate-files.sh`.
- [ ] 2.2 Test in `internal/bootstrap` citing the new scenario: `InitRepo` into a temp dir, scan every written file for `scripts/<path>` and fail on any path but `scripts/gate-files.sh` (D2). Oracle: the literal allowed set `{scripts/gate-files.sh}`. Activation: fail when `scripts/gate-files.sh` is never seen. Mutation: restore `scripts/merge-check.sh` in `indexMergeCheckRow`, expect `detection`. Generated checks: not needed (a fixed-text scan, no interacting inputs).
- [ ] 2.3 Spec delta applied; `task verify` and `ateam doctor --check` green; evidence recorded here. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
