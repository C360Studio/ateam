# Proposal: codex-live-hook-check-525
Approved-by:

## Track

`quick`: it changes no code, adds no Requirement and edits no spec, adds no exported surface, and touches no gate file, boot path or durability path. It records a live check.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Close #525 with its results comment and close this PR unmerged** (recommended). The check passed, so no fix is needed. #525's "Done when" asks for the results on the issue, and they are there. Nothing lands on `main`; the draft PR is closed and its worktree and branch are removed. The other option is to merge this PR as a documents-only change: this proposal and `tasks.md`, archived under `openspec/changes/archive/`, so `main` keeps the result too. It needs no code review, only the archive commit and your auto-merge go-ahead.
- **No follow-up issue** (recommended). Both events behave as #513 intended. The other option is to file one for a scripted live check (the driver below), which nobody has asked for.

## Why

#525 asks whether codex really accepts #513's hook output and gives the context to the model. #517's check ran the released binary and could not see hook results (#519, PR #524).

## Result (codex-cli 0.171.0, 2026-11-30)

`codex app-server` over stdio, from the main checkout, whose codex hooks are already trusted. `ZDOTDIR` pointed at an empty directory and `PATH` started with a directory whose `ateam` is a wrapper that logs each call before running the target build. One turn: `/ponytail on` plus a request to quote the `[ateam]` and `PONYTAIL MODE` lines.

| `ateam` | SessionStart | UserPromptSubmit | Model's reply |
| --- | --- | --- | --- |
| `c1c339c` (before #513) | `failed`: `hook returned invalid session start JSON output` | `failed`: `hook returned invalid user prompt submit JSON output` | `NONE` / `NONE` |
| `5b34a9e` (main) | `completed`, `context` entry with the `[ateam]` pickup and the ladder | `completed`, `context` entry with the ladder | quoted both lines verbatim |

Each wrapper log shows `hook --event session-start`, `before-prompt` and `turn-end --agent codex` ran through that build. `~/.codex/config.toml` hashed the same before and after.

## Scope & Non-Goals

- **In-bounds:** this change's two documents.
- **Non-goals:** PreCompact (#519, PR #524); `internal/hook`; #515's files; trusting this worktree's codex hooks.

## Definition of Done

- Results recorded on #525; the owner's choice above carried out.
