# Tasks: codex-hook-output-513

## 1. Approval

- [x] 1.1 Owner approves the proposal (`Approved-by: Coby Leuschke (2026-11-30) sha256:273eacfa33f4`).

## 2. Implementation

- [x] 2.1 Print only `hookSpecificOutput` for `--agent codex` (premise: `internal/hook/hook.go:461-473` `buildOutput` sets both keys; `buildOutputForAgent` at `:418-434` already branches for Antigravity; callers at `:167`, `:177`, `:198`, `:288`, `:290`). Accept: codex session-start and `/ponytail on` before-prompt JSON has exactly one top-level key, `hookSpecificOutput`, with `hookEventName` `SessionStart` / `UserPromptSubmit` and the context; claude and gemini output keeps both keys; `task mutate:check` detection for the codex branch removed. Done: `buildOutputForAgent` sets `Output.NestedContextOnly` for codex and `Output.MarshalJSON` drops the top-level key from the encoded JSON only, so in-process readers (the bench continuity fixtures, whose source is hashed into the grader digest the report goldens pin) keep `AdditionalContext`; `TestCodexHookOutputCarriesOnlyHookSpecificOutput`; `task mutate:check` detection for the flag not set, the condition made `true` (claude/gemini lose the top-level key) and the MarshalJSON clear removed.
- [x] 2.2 `docs/hook-flow.md:37` names the codex shape.
- [x] 2.3 File the codex PreCompact follow-up issue with the binary evidence. Done: #519.
- [ ] 2.4 One live `codex exec` prompt in this worktree with the patched binary; record whether the hook error is gone.
  Not run yet: `ateam doctor --check` reports codex has not trusted this worktree's project hooks; the owner's question is on PR #517.
- [x] 2.5 `task verify`, `ateam doctor --check`, `ateam bench --selftest`. Done at 62dc64f: all exit 0.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
