# Proposal: codex-gpt-6-2-astra-774
Approved-by: cglusky (2026-12-09) sha256:4186dd27fd3c

## Track

`design`: touches a gate file (`.agents/review-policy.json`). No spec Requirement changes; the model-review spec names no model IDs.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- When a reviewer or judge is picked from the codex models, the newer GPT-6.2 Astra is offered and launched first, ranked as strong as the current top models.
- Runs and reviews that already name the older GPT-6 Astra keep counting at the same strength; nothing that merged or is in flight is re-ranked.

## Why

`.agents/review-policy.json:4` ranks `codex:gpt-6-astra` in `frontier` but not `codex:gpt-6.2-astra`, the model the owner's local codex config defaults to. A run on gpt-6.2-astra is unranked at the merge gate, and `ateam review request` launches reviewers and judges on gpt-6-astra. Owner decision on #774 (2026-12-09): "gpt-6.2-astra as default".

## What Changes

1. `.agents/review-policy.json`: add `codex:gpt-6.2-astra` to `frontier`, immediately before `codex:gpt-6-astra`.
2. `internal/bootstrap/reference-tiers.json`: the same entry, so doctor's reference table matches.
3. `internal/review/compare_test.go`: the ADR table copy (`adrPolicy`).
4. `docs/adr/0002-model-tiers-and-effort-bands.md`: Status amendment, § 1 tier table and JSON copy.

## Non-goals

- Dropping `codex:gpt-6-astra` (design D2).
- Changing ranking or launch code; order already decides who is offered first (#704).
- Recording which efforts GPT-6.2 Astra accepts in the ADR effort row (not verified).

## Definition of Done

`task verify` passes. `ateam review compare --implementer claude:opus:high --reviewer codex:gpt-6.2-astra:high` passes. `ateam doctor --models` no longer warns that gpt-6.2-astra is newer than a listed member. `ateam review request --dry-run` lists gpt-6.2-astra before gpt-6-astra. The PR carries the owner's `gate-change-approved` at its live head.
