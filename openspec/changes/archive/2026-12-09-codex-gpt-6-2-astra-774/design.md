# Design: codex-gpt-6-2-astra-774

## Context

- `.agents/review-policy.json:4`: `frontier` lists `codex:gpt-6-astra` and no `codex:gpt-6.2-astra`.
- `internal/bootstrap/reference-tiers.json:7`: doctor's reference copy; `TestReferenceTiersMatchPolicy` (`internal/bootstrap/modeltiers_test.go:39`) fails when it drifts from the policy.
- `internal/review/compare_test.go:16`: `adrPolicy()` types the ADR table; `TestCommittedPolicyTiers` (`:112`) compares it to the committed policy.
- `docs/adr/0002-model-tiers-and-effort-bands.md:3,36,58`: Status line, § 1 tier table and JSON copy.
- `docs/model-review.md:72`: within a tier, entry order is the order `ateam review request` offers eligible reviewers, and with no `--reviewer` it launches the first (#704); `ateam doctor --models` warns on `gpt-6.2-astra` beside `codex:gpt-6-astra`.
- `internal/bootstrap/modellive.go:213`: gpt-6.2-astra parses as family `gpt-astra`, version 6.2, newer than 6.

## Goals / Non-Goals

Goal: gpt-6.2-astra runs are ranked `frontier` and offered first among codex entries. Non-goals are in the proposal.

## Decisions

**D1: placement (ruled by the owner on #774).** Option A (recommended, ruled): `frontier`, immediately before `codex:gpt-6-astra`; one entry in four copies, and request offers 6.2 first. Option B: `frontier` after `codex:gpt-6-astra`; same ranking, but request keeps launching 6-astra, against the ruling. Order among other providers' entries is unchanged: under `cross_provider`, a codex entry is only weighed against other non-implementer agents.
Adopter seam: an adopting repository with its own policy is unaffected; doctor's reference-table warning names the new entry as missing until it adds it, which is a warning, never a `--check` failure (`internal/bootstrap/modeltiers.go:51`).

**D2: keep `codex:gpt-6-astra` (open, recommended keep).** Option A (recommended): keep it after 6.2; records and in-flight PR lines naming it (for example PR #773's record) stay ranked, at the cost of one more entry. Option B: drop it; the list stays minimal, but any open PR or judge line naming gpt-6-astra reads as unranked and blocks against a ranked implementer until re-reviewed.

## Risks / Trade-offs

The tier rests on the owner's judgment and the model's family position, not a benchmark. The ADR effort row's note on which efforts GPT-6 Astra rejects is not extended to 6.2 (unverified); bands are per provider, so ranking does not depend on it.

## Migration Plan

None beyond the edit. Merged PRs are not rechecked.

## Open Questions

- D2 (owner ruling): keep `codex:gpt-6-astra` beside 6.2? Recommended: keep.
