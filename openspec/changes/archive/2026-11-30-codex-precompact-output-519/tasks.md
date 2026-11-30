# Tasks: codex-precompact-output-519

## 1. Approval

- [x] 1.1 Owner approves the proposal (`Approved-by: Coby Leuschke (2026-11-30) sha256:209abd9dc83d`).

## 2. Implementation

- [x] 2.1 Print `{"systemMessage": …}` for `--agent codex` on PreCompact (premise: `internal/hook/hook.go:431-455` `buildOutputForAgent` already branches for Antigravity and codex; PreCompact callers at `:301` and `:303`; `internal/bench/bench.go:698` calls codex pre-compact and discards the output). Accept: codex pre-compact stdout has exactly one top-level key, `systemMessage`, carrying `Auto-handoff checkpoint saved before compaction:` on the save path and `No auto-handoff saved before compaction` on the held-slot path; claude and gemini output unchanged; `task mutate:check` detection for the codex PreCompact branch removed. Done at 6a7c55a: `buildOutputForAgent` returns `Output{SystemMessage: …}` for codex on `PreCompact`, `HasPayload` counts it; `TestCodexPreCompactPrintsOnlySystemMessage`; `task mutate:check` detection for the branch disabled (`if false && …`), the codex condition dropped (claude/gemini get `systemMessage`) and `SystemMessage` removed from `HasPayload`.
- [x] 2.2 `docs/hook-flow.md:37` names the codex PreCompact shape.
- [x] 2.3 Live codex runs per the approved decision; record the control and patched results on the PR. Done: `codex exec --json` with `model_auto_compact_token_limit=4000` compacted and fired the hook but reports no hook result anywhere (stdout, stderr with `RUST_LOG`, rollout, codex's sqlite stores), so both runs drove `codex app-server` (codex-cli 0.171.0) from the main checkout: one turn, then `thread/compact/start`, reading `hook/completed`. Released `ateam` v0.4.10-3 (5b34a9e): PreCompact `failed`, `hook returned invalid PreCompact hook JSON output`. This branch (6a7c55a, through a logging wrapper): PreCompact `completed`, the checkpoint text as a `warning` entry. Codex runs hooks in a login `zsh`, whose profile put `~/.local/bin` ahead of a `PATH` prefix, so the patched run set an empty `ZDOTDIR`; the wrapper log shows it ran. Nothing written to `~/.codex/config.toml`. Recorded on PR #524.
- [ ] 2.4 `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so. Done: codex (gpt-6-astra, high) APPROVE at 5208b49; branch already contained main (5b34a9e); archived on the coordinator's release.
