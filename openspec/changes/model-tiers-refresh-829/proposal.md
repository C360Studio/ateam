# Proposal: model-tiers-refresh-829
Approved-by: cglusky (2026-12-26) sha256:e3fe67b3e08e

## Track

`design`: touches a gate file (`.agents/review-policy.json`). No spec Requirement changes; the model-review spec names no tier entry this change moves.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- When a run or review uses Anthropic's newest Opus or Sonnet model, it is ranked at the merge gate in the same tier as its older family members, and reviewer picks offer the newer version ahead of the previous one.
- When a run or review uses OpenAI's Terra model or Google's Helium model, it counts in the lightest tier, so it can review only work done by a model in that tier.
- When a run uses OpenAI's maximum effort with automatic delegation, it counts in the top effort group, so a top-group reviewer of the same tier can review it. ateam still suggests the ordinary high effort for reviews, never this one.
- Google's retired Argon model is no longer ranked or offered as a reviewer. An open pull request that names it needs a new review or a corrected line before it can merge; merged work is not rechecked.

## Why

Issue #829: the tiers and bands are behind the current lineups, and an unranked run against a ranked one is a finding that blocks a merge. The owner ruled the placements on 2026-12-26 (issue #829, § Owner rulings).

## What Changes

In `.agents/review-policy.json`, `internal/bootstrap/reference-tiers.json` and ADR 0002:

| Entry | Change |
| --- | --- |
| `claude:claude-opus-5-6` | added to `frontier`, ahead of `claude:claude-opus-5-5` |
| `claude:claude-sonnet-5-6` | added to `workhorse`, ahead of `claude:claude-sonnet-5-5` |
| `codex:gpt-6.1-terra` | added to `light`, ahead of `codex:gpt-6-luna` |
| `gemini:gemini-helium` | added to `light`, ahead of `gemini:gemini-4-hydrogen` |
| `gemini:gemini-4-argon` | removed from `workhorse` |

Codex effort `ultra` becomes the last entry of the `high` band in the policy and ADR 0002; the reference table has no bands. Tests that pin the live lists follow.

## Non-goals

- Codex effort `persistent`, which stays unranked, and the Gemini effort bands, which already cover Helium.
- Any change to `ateam doctor --models` or to ranking and offer code.
- Test fixtures that use `gemini-4-argon` in a policy of their own.

## Definition of Done

`task verify` passes. Tests cover each new ranking and show that a codex reviewer at the high band is still offered at `high`, not `ultra`. The pull request carries the owner's `gate-change-approved` at its live head.
