# Design: model-tiers-refresh-829

## Context

- `.agents/review-policy.json:4-6,10`: the three tiers and the codex bands; none of the four new models nor `ultra` is listed, and `gemini:gemini-4-argon` is the first Gemini entry of `workhorse`.
- `internal/bootstrap/reference-tiers.json:5,16,20,28,31`: the same tier entries, no bands. `TestReferenceTiersMatchPolicy` (`internal/bootstrap/modeltiers_test.go:41`) fails when the two drift.
- `internal/bootstrap/modeltiers.go:68-88`: `compareTiers` walks reference entries only, so an adopter that keeps Argon gets no warning for it from plain `doctor`, and one lacking the new models gets a warning that never fails `--check`.
- `internal/review/compare.go:191-226`: `EligibleReviewers` offers entries in tier order; `:232-245`: `bandValue` returns the first value of a band above low, so `ultra` listed last is never the offered effort.
- `internal/review/compare_test.go:16-22`: `adrPolicy()` copies the ADR tables; `TestCommittedPolicyTiers` compares it with the committed policy; `:59` pins the "did you mean" list for `GPT-6`, which gains Terra; `:144,159,160` rank Argon.
- `internal/review/launch_test.go:53,57`: offer order. `internal/review/alias_test.go:34-37`: uses Argon as the workhorse Gemini model of `adrPolicy()`.
- `docs/adr/0002-model-tiers-and-effort-bands.md:3,23-24,36-38,46,58-60,64,86`: Status, effort parameters, tier and band tables, JSON sketch, and a loose-text example that names Argon.
- IDs checked this session: the codex CLI catalogue (`~/.codex/models_cache.json`, fetched 2026-12-26, client 0.180.0) lists `gpt-6.1-terra` and offers `ultra` on it, on every Astra and on every Sol, not on Luna; `agy models` lists `gemini-helium` at `low` to `xhigh` and no Argon; the installed Claude Code binary carries `claude-opus-5-6` and `claude-sonnet-5-6`.

## Goals / Non-Goals

Goal: runs on the current models and at `ultra` are ranked, and no retired model is offered. Non-goals are in the proposal.

## Decisions

**D1: placement (owner ruling, 2026-12-26; recommended A).** Option A (recommended): the placements in issue #829, each new entry immediately ahead of its older or predecessor entry. Cost: four entries in each copy. It forecloses a Terra or Helium run reviewing workhorse work. Option B: Terra or Helium in `workhorse`; same cost, but it lets a model priced and described below Sol and Neon review their work.

**D2: `gemini-4-argon` (owner ruling, 2026-12-26; recommended A).** Option A (recommended): remove it. Google routes its requests to Carbon, so an Argon line no longer says which model ran. A pull request naming Argon then reads as unranked; no pull request is open today. Option B: keep it last in `workhorse`; old lines stay ranked, but `ateam review request` keeps offering a retired model.

**D3: `ultra` (owner ruling, 2026-12-26; recommended A).** Option A (recommended): last in the codex `high` band. A same-tier `high` reviewer passes against an `ultra` implementer, as it does for `max`, and the offered effort stays `high`. Option B: leave it unranked; every `ultra` run then blocks against a ranked run of its tier.

Adopter seam: an adopter with its own policy sees nothing change at its gate. `ateam doctor` names the four missing entries as a warning until they are added; it does not mention `ultra`, because the reference table has no bands, nor Argon unless `--models` runs with a Gemini key. An adopter who does nothing keeps the old ranking.

## Risks / Trade-offs

Tiers rest on the owner's judgment, not a benchmark. The gate and `ateam review request` rank by `origin/main`'s policy, so this pull request itself is still ranked by the old one and names its model as `opus`.

## Migration Plan

None beyond the edit. Merged pull requests are not rechecked.

## Open Questions

None: the owner ruled D1, D2 and D3 on issue #829.
