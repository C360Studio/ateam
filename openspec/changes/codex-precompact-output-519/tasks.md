# Tasks: codex-precompact-output-519

## 1. Approval

- [x] 1.1 Owner approves the proposal (`Approved-by: Coby Leuschke (2026-11-30) sha256:209abd9dc83d`).

## 2. Implementation

- [ ] 2.1 Print `{"systemMessage": …}` for `--agent codex` on PreCompact (premise: `internal/hook/hook.go:431-455` `buildOutputForAgent` already branches for Antigravity and codex; PreCompact callers at `:301` and `:303`; `internal/bench/bench.go:698` calls codex pre-compact and discards the output). Accept: codex pre-compact stdout has exactly one top-level key, `systemMessage`, carrying `Auto-handoff checkpoint saved before compaction:` on the save path and `No auto-handoff saved before compaction` on the held-slot path; claude and gemini output unchanged; `task mutate:check` detection for the codex PreCompact branch removed.
- [ ] 2.2 `docs/hook-flow.md:37` names the codex PreCompact shape.
- [ ] 2.3 Live codex runs per the approved decision; record the control and patched results on the PR.
- [ ] 2.4 `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
