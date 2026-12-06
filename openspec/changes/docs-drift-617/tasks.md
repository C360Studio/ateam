# Tasks: docs-drift-617

## 1. Approval

- [ ] 1.1 Owner approves the proposal (D1, D2) at the digest `task spec:queue` prints.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 `docs/hook-flow.md:33,35,70`: no lease is written on the default branch; `:68` herdr sentence names `HERDR_PANE_ID` as recorded; `:37` `ateam state mode on|off`. Accept: no line says `before-prompt` refreshes the lease unconditionally or that `HERDR_*` is ignored.
- [ ] 2.2 `docs/adoption.md` writer-state table and limits: `none` in the default-branch checkout is not free. Accept: a daemon reading the section learns a live main-checkout session reads `none`.
- [ ] 2.3 D1: `cmd/ateam/main.go:639` `next_steps`; new test in `cmd/ateam` pinning the corrected sentence, citing the harness requirement that covers init output. Accept: the test fails on the old string (mutation via `task mutate:check`).
- [ ] 2.4 `README.md:172` skills (8); `:22` compaction for Claude Code, Codex CLI and Gemini CLI, `agy` none; `:38-39` install tag per D2.
- [ ] 2.5 `docs/daily-use.md:48` `ateam state mode on|off`.
- [ ] 2.6 `openspec/specs/harness/spec.md` *Committed team settings file* key list adds `queue` (delta in this change).
- [ ] 2.7 `.agents/protocol.md:41` Gate 1 adds `ui:build`.
- [ ] 2.8 `task verify`, `ateam doctor --check` green. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
