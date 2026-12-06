# Tasks: taskfile-targets-618

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Replace the 28 `task <name>` mentions other than `task verify` in `internal/bootstrap/templates.go` with the `ateam` commands D1 names (premise: a fresh `ateam init` writes `task spec:check` ×7, `task mutate:check` ×6, `task spec:queue` ×5, `task merge:check` ×5, `task test:spec` ×4, `task test:unit` ×1, counted at `9f030ed`). Update any repository copy a parity test binds to a changed template, and no other repository text (D3). Accept: a fresh init names no `task` target but `verify`.
- [ ] 2.2 `README.md` Quick start sample `verify` target gains `ateam state spec-check`, `ateam test-spec` and `ateam doctor --check` after the placeholder line (D2).
- [ ] 2.3 Test in `internal/bootstrap` citing the new scenario: `InitRepo` into a temp dir, scan every written file for `` `task <name> `` and fail on any name but `verify`; read `README.md` and fail when the Quick start sample lacks any of the three `ateam` lines. Oracle: the literal allowed set `{verify}` and the three literal lines. Mutation: restore one `task test:spec` in the preflight template, expect `detection`. Generated checks: not needed (a fixed-text scan, no interacting inputs).
- [ ] 2.4 Spec delta applied; `task verify` and `ateam doctor --check` green; evidence recorded here. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
