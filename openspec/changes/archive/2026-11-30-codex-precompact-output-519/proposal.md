# Proposal: codex-precompact-output-519
Approved-by: Coby Leuschke (2026-11-30) sha256:209abd9dc83d

## Track

`quick`: it adds no Requirement and edits no spec (*Lifecycle hook normalization under 10ms*, scenario *Automatic compaction handoff*, says the hook "returns its pickup context" without naming a JSON shape; the test cites it), touches one capability (`harness`), adds no exported surface reachable from an adopting repository, and touches no gate file, boot path or durability path: the checkpoint write is unchanged, only the JSON `ateam hook --event pre-compact --agent codex` prints changes.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Codex PreCompact prints `{"systemMessage": "<checkpoint text>"}`** (recommended). After this, a codex compaction in a repository with the ateam hooks shows the user the same line it shows today in Claude (`Auto-handoff checkpoint saved before compaction:` plus the five fields, or `No auto-handoff saved before compaction: handoff slot … is held by …`) instead of, probably, a failed hook. `systemMessage` is shown to the user, not the model; codex 0.171.0 accepts no field that reaches the model on this event. The other option is to print nothing for codex on PreCompact: the checkpoint is still saved, but the held-slot warning is lost too.
- **Claude, Gemini and Antigravity are unchanged** (recommended). None reports an error today. The other option is to move Claude and Gemini to `systemMessage` too, which nobody has tested.
- **Two live codex runs confirm it** (recommended): one forced compaction (`codex exec -c model_auto_compact_token_limit=<small>`) with the released `ateam` as a control, which shows whether codex really fails the hook today, and one with this branch's `ateam`. Both run from the main checkout, whose codex hooks are already trusted (as for #513), so I write nothing to `~/.codex/config.toml`; each writes a pre-compact auto-handoff into main's gitignored `.ateam/state.json` `codex@main` slot and costs a few model calls. The other option is the unit test against the schema only.

## Why

#519, the follow-up #513's approved proposal named. The codex-cli 0.171.0 binary embeds the JSON Schema it validates hook output against. `pre-compact.command.output` has `"additionalProperties": false` and only `continue`, `stopReason`, `suppressOutput` and `systemMessage`: no `hookSpecificOutput`, unlike `session-start.command.output`. `buildOutputForAgent` (`internal/hook/hook.go:431-455`) prints `{"hookSpecificOutput":{"hookEventName":"PreCompact","additionalContext":…}}` for codex on both PreCompact returns (`:301`, `:303`), which that schema rejects.

## What Changes

1. `buildOutputForAgent` returns `Output{SystemMessage: text}` for `--agent codex` on `PreCompact`; `Output` gains a top-level `systemMessage` field and `HasPayload` counts it.
2. A test: codex pre-compact stdout decodes strictly into exactly `{"systemMessage": …}` carrying the checkpoint text, on the saved and the held-slot paths; claude and gemini pre-compact output is unchanged.
3. `docs/hook-flow.md:37` states the codex PreCompact shape.

## Scope & Non-Goals

- **In-bounds:** `internal/hook/hook.go`, `internal/hook/hook_test.go`, `docs/hook-flow.md`.
- **Non-goals:** Claude's and Gemini's PreCompact shapes; codex SessionStart/UserPromptSubmit (#513, shipped); #515 (`.agents/hosts/herdr.toml`); trusting this worktree's codex hooks.

## Definition of Done

- The codex test passes and is shown able to fail with `task mutate:check`; the live runs' results are recorded on the PR, or their absence is.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
