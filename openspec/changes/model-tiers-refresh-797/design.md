# Design: model-tiers-refresh-797

## Context

- `.agents/review-policy.json:4-6`: `frontier` lists `claude:claude-fable-5-1` and `codex:gpt-6.2-astra`; `workhorse` lists `codex:gpt-6.1-sol` and `gemini:gemini-4-neon`; `light` lists `claude:claude-haiku-4-5` and `gemini:gemini-4-hydrogen`. None of the four new IDs is listed.
- `internal/bootstrap/reference-tiers.json:7,8,15,22`: the same entries; `TestReferenceTiersMatchPolicy` (`internal/bootstrap/modeltiers_test.go:39`) fails when the two drift.
- `internal/bootstrap/modeltiers.go:51-53`: `CheckReferenceTiers` warns, never fails `--check`, when an adopter's tiers lack a reference entry.
- `internal/bootstrap/modellive.go:213`: family stem plus version; `claude-fable-5-2` is family `claude-fable` 5.2, `claude-haiku-5-5` is `claude-haiku` 5.5, so doctor's `--models` warns on each until listed.
- `internal/review/compare_test.go:16-18`: `adrPolicy()` copies the ADR table; `TestCommittedPolicyTiers` (`:113`) compares it to the committed policy; `:59` pins the "did you mean" list for vague `GPT-6` text, which gains the two codex entries.
- `internal/review/launch_test.go:49-57`: candidate order under `cross_provider`, which follows entry order.
- `docs/adr/0002-model-tiers-and-effort-bands.md:3,36-38,58-60`: Status line, § 1 table, JSON sketch.
- Sources checked this session: `~/.codex/models_cache.json` (codex CLI catalog, fetched 2026-12-12) lists `gpt-6.3-astra`, `gpt-6.2-sol`, `gpt-6.2-astra`, `gpt-6.1-terra`, `gpt-6.1-sol` and older; the Claude Code 2.1.346 binary carries `claude-fable-5-2` and `claude-haiku-5-5`; the `agy` binary's catalog carries no gemini newer than `gemini-4-carbon`/`-neon`/`-hydrogen`. `ateam doctor --models` ran with no key and checked nothing.

## Goals / Non-Goals

Goal: the newest model of every listed family is ranked and offered first within its provider. Non-goals are in the proposal.

## Decisions

**D1: placement of the four new IDs (recommended A).** Option A (recommended): each goes into its family's existing tier, immediately before its newest listed member, and every older entry stays; four entries in four copies, older records (for example a PR naming `gpt-6.2-astra`) stay ranked. Option B: replace the older entries; shorter lists, but every open PR or judge line naming a dropped model reads as unranked and blocks against a ranked implementer until re-reviewed. The aliases `claude:fable` and `claude:haiku` keep their tiers either way.
Adopter seam: an adopter with its own policy is unaffected until it adds the entries; doctor's reference-table warning names each missing one, and never fails `--check`.

**D2: gemini-4-neon and gemini-4-hydrogen tiers (owner ruling; recommended A).** The coordinator reports Google's "Latest Gemini models" page calling neon a flagship reasoning model beside carbon and hydrogen the default general-purpose model; the `agy` catalog offers neon the same effort levels as carbon (up to `xhigh`) and hydrogen the same as argon (up to `high`). Option A (recommended): keep neon in `workhorse` and hydrogen in `light`, the owner's #405 ruling, since no new model arrived and offered effort levels and marketing labels are not strength evidence. Option B: move neon to `frontier`; a neon run could then review a frontier implementer, the risky direction if the label overstates it. Option C: move hydrogen to `workhorse`; same risk one tier down. Either move is one line in four copies plus test updates.

**D3: gpt-6.1-terra (recommended A).** It is in the codex catalog and listed in no tier; ateam has never ranked a Terra model. Option A (recommended): leave it unranked; a Terra run passes only against another unranked run, as today. Option B: rank it now; there is no source in this session for which tier, so it would be a guess.

## Risks / Trade-offs

Tiers rest on the owner's judgment and each model's family position, not a benchmark. No ID was confirmed against a provider API; each was read from a locally installed client catalog that could list an ID the API later renames.

## Migration Plan

None beyond the edit. Merged PRs are not rechecked.

## Open Questions

- D2 (owner ruling): keep gemini-4-neon in `workhorse` and gemini-4-hydrogen in `light`? Recommended: keep both (A).
- D3 (owner ruling): leave gpt-6.1-terra unranked? Recommended: leave it (A).
