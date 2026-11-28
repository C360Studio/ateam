# Proposal: other-forge-pr-handoff-459
Approved-by: Coby Leuschke (2026-11-28) sha256:acfbd6b3842e

## Track

`quick`: it modifies one existing harness Requirement (one scenario's wording plus one new scenario) and adds none, touches one capability, adds no exported surface, and touches no gate file or boot path. It changes no write or storage of a handoff; it only narrows which cached PR cards may mark one stale, so fewer slots are dropped, never more.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **With GitHub and Gitea both configured, a pull request on the forge you are not using no longer makes a live handoff look finished.** Today a merged Gitea PR #42 makes a handoff about GitHub PR #42 stale, pickup deletes its slot, and another session may overwrite it. After this, only pull requests of the active forge count, the rule the next-issue pick and the handoff commit status already use.
- **The `PR #<n>` shown beside a handoff names only an active-forge pull request.** A Gitea PR on the same branch name no longer labels a GitHub handoff, and a merged Gitea PR no longer hides the label of an open GitHub PR with the same number.
- **A cached PR card whose forge cannot be told (no `forge` field and no `GH-`/`GT-` id prefix) no longer counts either** (recommended: forge sync writes both, so only hand-made or very old cache entries lack them). The other option is to keep counting such cards on every forge.

## Why

#459, from the whole-repository review at `review/whole/2026-11-28-7629666`. `handoffStaleReasonsAt` (`internal/state/state.go:1061-1116`), `isPRClosedOnBoard` (`:3262`) and `handoffPRLabel` (`:3274`) compare PR numbers and branches against cards from every forge, while `computeNext`, `HandoffCommitStatuses` and prune scope by forge. Reproduced in the issue: GitHub active with Gitea configured, open `GH-PR-42`, merged `GT-PR-42`, goal "Review PR #42 comments" by S1; pickup by S2 reports `PR #42 is closed/merged` and the slot is gone after the prune.

## What Changes

1. `handoffStaleReasonsAt`, `isPRClosedOnBoard` and `handoffPRLabel` consider only PR cards with `cardForgeProvider(c) == st.Forge.Provider`.
2. Harness spec delta: the stale-handoff scenario says "on the active forge"; a new scenario covers the dual-forge case.

## Scope & Non-Goals

- **In-bounds:** those three functions in `internal/state/state.go`, their tests, the harness spec delta.
- **Non-goals:** keying handoffs by card ID; review-checkout prune (`prune.go`), which already reads "no cached PR on any forge is open" by design; the board UI; Gitea-only and local repositories, where only one forge's cards exist.

## Definition of Done

- Tests: the issue's repro (no reasons, slot survives prune, guarded write refused) and a same-forge control that still goes stale; the two label cases; each shown able to fail with `task mutate:check`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
