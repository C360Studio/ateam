# Tasks: init-merge-check-681

## 1. Approval

- [x] 1.1 Owner approves the proposal: judged under hold-my-beer by codex (gpt-6-astra, medium) at sha256:97788c736532, D1 and D2 as written, quick track confirmed (https://github.com/C360Studio/ateam/pull/698#issuecomment-7484071487).

## 2. Implementation

- [x] 2.1 In `internal/bootstrap/templates.go`, the Where cell of `agentsMergeCheckRow` and `indexMergeCheckRow` cites `ateam review gate` instead of `scripts/merge-check.sh` (D1; premise: a fresh `ateam init` names `scripts/merge-check.sh` once in `AGENTS.md` and once in `.agents/rules-index.md`, counted at `65640c6`). Accept: a fresh init names no `scripts/` path but `scripts/gate-files.sh`.
- [x] 2.2 Test in `internal/bootstrap` citing the new scenario: `InitRepo` into a temp dir, scan every written file for `scripts/<path>` and fail on any path but `scripts/gate-files.sh` (D2). Oracle: the literal allowed set `{scripts/gate-files.sh}`. Activation: fail when `scripts/gate-files.sh` is never seen. Mutation: restore `scripts/merge-check.sh` in `indexMergeCheckRow`, expect `detection`. Generated checks: not needed (a fixed-text scan, no interacting inputs).
- [x] 2.3 Spec delta applied; `task verify` and `ateam doctor --check` green; evidence recorded here. Gate files: this change will touch none.
  Evidence at `8678829`: `task verify` exit 0 on a clean tree (after `task ui:install`, which this worktree lacked); `ateam doctor --check` exit 0. A fresh `ateam init` now names no `scripts/` path but `scripts/gate-files.sh`; both `merge:check+review` rows cite `ateam review gate`, and the `AGENTS.md` row keeps `.agents/protocol.md`. Test: `TestInitNamesNoUnshippedScript` in `internal/bootstrap/tasktargets_test.go` (oracle: the literal allowed set `{scripts/gate-files.sh}`; activation: it fails when `scripts/gate-files.sh` is never seen; it also fails if init ever writes a `scripts/` file, so the allowance stays honest). Mutation: `task mutate:check` overlay restoring `scripts/merge-check.sh` in `indexMergeCheckRow` → `detection` (`generated .agents/rules-index.md names scripts/merge-check.sh, which ateam init does not ship`). Generated checks: not used, since this is a fixed-text scan with no interacting inputs. Spec delta applied to `openspec/specs/harness/spec.md`.

## 3. Close

- [x] 3.1 After the approving review record (https://github.com/C360Studio/ateam/pull/698#issuecomment-7484626537): archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
