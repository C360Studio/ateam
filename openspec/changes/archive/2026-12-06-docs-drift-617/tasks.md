# Tasks: docs-drift-617

## 1. Approval

- [x] 1.1 Owner approves the proposal (D1, D2) at the digest `task spec:queue` prints: judged Yes under hold-my-beer by codex (gpt-6-astra, medium) at sha256:f0c2e9fb864f, D1 and D2 as recommended (https://github.com/C360Studio/ateam/pull/667#issuecomment-7462409849).

## 2. Implementation

- [x] 2.1 `docs/hook-flow.md:33,35,70`: no lease is written on the default branch; `:68` herdr sentence names `HERDR_PANE_ID` as recorded; `:37` `ateam state mode on|off`. Accept: no line says `before-prompt` refreshes the lease unconditionally or that `HERDR_*` is ignored.
- [x] 2.2 `docs/adoption.md` writer-state table and limits: `none` in the default-branch checkout is not free. Accept: a daemon reading the section learns a live main-checkout session reads `none`.
- [x] 2.3 D1: `cmd/ateam/main.go:639` `next_steps`; new test in `cmd/ateam` pinning the corrected sentence, citing the harness requirement that covers init output. Accept: the test fails on the old string (mutation via `task mutate:check`).
- [x] 2.4 `README.md:172` skills (8); `:22` compaction for Claude Code, Codex CLI and Gemini CLI, `agy` none; `:38-39` install tag per D2.
- [x] 2.5 `docs/daily-use.md:48` `ateam state mode on|off`.
- [x] 2.6 `openspec/specs/harness/spec.md` *Committed team settings file* key list adds `queue` (delta in this change).
- [x] 2.7 `.agents/protocol.md:41` Gate 1 adds `ui:build`.
- [x] 2.8 `task verify`, `ateam doctor --check` green. Gate files: this change will touch none.

## 3. Close

- [x] 3.1 After the approving review record (codex (gpt-6-astra, medium), Verdict: APPROVE at `40a18eb`, https://github.com/C360Studio/ateam/pull/667#issuecomment-7463074289): archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
