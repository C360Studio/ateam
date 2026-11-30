# Proposal: codex-hook-output-513
Approved-by: Coby Leuschke (2026-11-30) sha256:273eacfa33f4

## Track

`quick`: it adds no Requirement and edits no spec (*Lifecycle hook normalization under 10ms* covers per-agent hook output; the test cites it), touches one capability (`harness`), adds no exported surface, and touches no gate file, boot path or durability path. It changes only the JSON shape `ateam hook --agent codex` prints.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Codex gets only `hookSpecificOutput` on SessionStart and UserPromptSubmit** (recommended). After this, a codex session in a repository with the ateam hooks no longer shows `Hook failed … invalid session start JSON output`, and receives the ateam status line it loses today. The same fix covers UserPromptSubmit, which prints the same two-key shape when a prompt switches the Ponytail mode or an MCP warning fires, through the same function. The other option is SessionStart only, which leaves a `/ponytail on` in codex failing the same way.
- **Claude and Gemini keep both keys, unchanged** (recommended). Neither reports an error today, and dropping the top-level key for them would be a change nobody has tested. The other option drops it for all three agents.
- **Codex PreCompact is a follow-up, not this change** (recommended). The codex 0.171.0 binary has a hook-specific output type for SessionStart and UserPromptSubmit but none for PreCompact, and carries the message `this event cannot emit additionalContext`, so the pre-compact checkpoint line may fail in codex too; that is unconfirmed. On approval I file it as an issue with that evidence. The other option is to print nothing on codex PreCompact here (the checkpoint is still saved; codex only loses the confirmation line).
- **One live codex prompt confirms the fix** (recommended), the point the issue leaves open: one `codex exec` prompt in this worktree with the patched binary, checking the hook error is gone. If codex needs this worktree's project hooks trusted first, I ask you before writing that trust to `~/.codex/config.toml`. The other option is the unit test only.

## Why

#513, found in the first live herdr review launch (ateam v0.4.10, codex-cli 0.172.0). `buildOutput` (`internal/hook/hook.go:461-473`) sets `additionalContext` at the top level and inside `hookSpecificOutput` for every non-Antigravity agent. Codex validates the output strictly and rejects the top-level key, so every codex session shows the hook failure and never receives the context line.

## What Changes

1. `buildOutputForAgent` (`internal/hook/hook.go:418-434`) leaves the top-level `additionalContext` empty for `--agent codex`; `hookSpecificOutput` is unchanged.
2. A test: `--agent codex` session-start and a `/ponytail on` before-prompt print JSON whose only top-level key is `hookSpecificOutput`, carrying `hookEventName` and the context; `--agent claude` and `--agent gemini` still print both keys.
3. `docs/hook-flow.md:37` states the codex shape.

## Scope & Non-Goals

- **In-bounds:** `internal/hook/hook.go`, `internal/hook/hook_test.go`, `docs/hook-flow.md`.
- **Non-goals:** codex PreCompact output (follow-up, above); #514, #516 and #515 (review request prompt, notify host, herdr launch flags); the Claude, Gemini and Antigravity shapes.

## Definition of Done

- The codex test passes and is shown able to fail with `task mutate:check`; the live codex prompt shows no hook error, or its absence is recorded.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
