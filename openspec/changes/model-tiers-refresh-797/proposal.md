# Proposal: model-tiers-refresh-797
Approved-by: cglusky (2026-12-12) sha256:e3b53fd743e3

## Track

`design`: touches a gate file (`.agents/review-policy.json`). No spec Requirement changes; the model-review spec names no tier entries.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- When a run or review uses OpenAI's newest top model or its newest mid-size model, Anthropic's newest Fable model, or Anthropic's newest Haiku model, it is ranked at the merge gate in the same tier as its older family members, and reviewer and judge picks offer the newest one first within its provider.
- Runs and reviews that already name an older model keep counting at the same strength; nothing merged or in flight is re-ranked.
- Google's two newest non-flagship models stay in the tiers they hold now; neither is moved up.
- OpenAI's newer Terra model, a family ateam has never ranked, stays unranked and passes only against another unranked run.

## Why

Owner, 2026-12-12, on #797: "ensure we have latest models for claude and gemini as well", widening the issue's codex scope to every provider. `internal/bootstrap/reference-tiers.json` is the table `ateam doctor` compares every adopter's policy against, and this repository's `.agents/review-policy.json` must match it. Until a model is listed, a run on it passes the merge gate only as unranked, and `ateam review request` offers the older models first.

## What Changes

Each new entry goes immediately ahead of its older family members, in both files, with every other entry kept (design D1):

| Tier | New entry | Ahead of | How the ID was checked |
| --- | --- | --- | --- |
| `frontier` | `codex:gpt-6.3-astra` | `codex:gpt-6.2-astra` | codex CLI catalog `~/.codex/models_cache.json` (fetched 2026-12-12, client 0.177.3) |
| `workhorse` | `codex:gpt-6.2-sol` | `codex:gpt-6.1-sol` | same catalog |
| `frontier` | `claude:claude-fable-5-2` | `claude:claude-fable-5-1` | string in the installed Claude Code 2.1.346 binary |
| `light` | `claude:claude-haiku-5-5` | `claude:claude-haiku-4-5` | same binary |

Gemini: no newer ID. The installed `agy` binary's catalog names `gemini-4-carbon`, `gemini-4-neon`, `gemini-4-argon`, `gemini-4-hydrogen` and flash models up to `gemini-3.8-flash`, all already listed except the older `gemini-3.5-flash-lite`. Placement of neon and hydrogen: design D2.

`ateam doctor --models` checked none of these IDs: no provider key is set here.

Also updated: the ADR 0002 copies (Status, § 1 table, JSON sketch) and the tests that pin the lists (`internal/review/compare_test.go`, `internal/review/launch_test.go`).

## Non-goals

- Dropping any existing entry (design D1), ranking `gpt-6.1-terra` (D3) or `gemini-3.5-flash-lite`.
- Effort bands: codex's catalog also offers `ultra` (and `persistent` on 6.3-astra), which no band maps; a run at those efforts stays unranked. Not requested.
- Changing ranking or launch code: entry order already decides who is offered first (#704).

## Definition of Done

`task verify` passes. `ateam review compare --implementer claude:opus:high --reviewer codex:gpt-6.3-astra:high` passes, and so does each new entry against an implementer of its tier. `ateam review request --dry-run` lists each new entry ahead of its older family member. With a key, `ateam doctor --models` would no longer warn on them (not runnable here). The PR carries the owner's `gate-change-approved` at its live head.
