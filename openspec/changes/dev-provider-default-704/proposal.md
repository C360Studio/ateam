# Proposal: dev-provider-default-704
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:9219bf939269

## Track

`quick`: it adds no Requirement (both sentences are guidance, and the order they describe is today's behaviour, so the change carries no spec delta and sets `skip_specs`), touches one capability, adds no exported surface, and touches no gate file, boot path or durability path (`.agents/skills/coordinate/SKILL.md`, `docs/model-review.md` and one test in `internal/bootstrap/`).

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. A coordinator starts developer runs on its own provider unless you name another** (recommended). Today the coordinate skill § 2 names a tier and effort but no provider, so a gemini coordinator scanning `model_tiers` picks `claude:opus`, the first frontier entry. After this, it launches on its own agent (claude, codex or gemini) and, when you have named a different one, says so in one line of its owner message. No policy field is added (#705 feature freeze). This takes over #641's default-developer item.
- **D2. Within a tier, entry order is reviewer preference, documented and not changed** (recommended). `ateam review request` already offers eligible reviewers in `model_tiers` array order and launches the first (`EligibleReviewers`, `internal/review/compare.go:193`; `eligible[0]`, `cmd/ateam/reviewlaunch.go:434`). One sentence in `docs/model-review.md` says so: a team that wants `codex:gpt-6.2-astra` before `claude:opus` lists it first. Reordering is a gate-file edit to the team's own policy, approved as usual. `ateam doctor` does not warn on reordering: its reference-table check looks entries up by name (`compareTiers`, `internal/bootstrap/modeltiers.go:68`); a new subtest pins that.

## Why

#704: an Antigravity coordinator on `C360Studio/semmachina` launched `claude:opus` developer runs instead of staying on gemini, and `ateam review request` offered `claude:opus` ahead of `codex:gpt-6.2-astra` for a gemini implementer because nine claude entries come first in `frontier`.

## What Changes

1. `.agents/skills/coordinate/SKILL.md` § 2 (shipped to adopters unchanged through the root embed, #619): the sentence of D1, beside "Use the developer's default route".
2. `docs/model-review.md`, the `model_tiers` paragraph under *Upgrade and troubleshooting*: the sentence of D2.
3. `internal/bootstrap/modeltiers_test.go` `TestCheckReferenceTiers`: a `reordered` subtest, the reference tiers with each array reversed, expecting no warnings.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** `default_developer`, `default_reviewer` or any provider-preference field; reordering ateam's own `model_tiers`; changing `EligibleReviewers`; how each host reports the coordinator's provider (the coordinator is the agent it runs as and knows it).

## Definition of Done

- Both sentences in place; the `.claude/skills/coordinate` adapter is a pointer and needs no change; `ateam doctor --check` green.
- The `reordered` subtest passes, and fails under a mutant making `compareTiers` order-sensitive (`task mutate:check`, `detection`).
- `task verify` green.
