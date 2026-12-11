# Proposal: routing-panel-786
Approved-by:

## Track

`quick`: it changes two existing Requirements of one capability (`model-review`) and adds none; it touches no gate file, boot path, durability path or `design_paths` glob (`internal/web/routing.go`, its tests, `ui/src/lib/` and `ui/e2e/` only). The `/api/model-routing` answer gains fields, but it is the board's own read API, not a documented interface an adopting repository builds on.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. A policy that declares tiers but no routes shows "Live gate", not "Not configured"** (recommended (a)). Today this repository, and every adopter on the default setup, is told routing was never set. After: (a) the panel's badge reads "Live gate" and it lists what the merge gate actually uses; (b) reuse "Eligible route", which would suggest a route was checked when none exists.
- **D2. The panel lists the live gate in full** (recommended (a)). (a) Each tier with its models, whether a reviewer must come from another provider, whether a judge may approve proposals (hold-my-beer), and who starts the reviewer, with "manual (default)" or "off (default)" when the policy leaves a key out; (b) show only counts per tier. Effort bands, design paths and the gate-proposal judge switch are not shown.
- **D3. Routes are shown as optional when absent** (recommended). The panel says routes are an optional, stricter path this policy leaves unset, and points to the model review guide instead of the setup command.
- **D4. "Not configured" means the policy file is missing, and nothing else** (recommended). Invalid, unavailable, eligible and blocked keep their meaning; a policy with routes shows its route cards as today, plus its tiers when it declares them.

## Why

#786, found by the owner on 2026-12-11: since ADR 0002 and ADR 0003 the tiers, bands, `cross_provider`, `hold_my_beer` and `review_launch` are the live gate and `routes` is optional (protocol § 4), but `internal/web/routing.go` reports only on routes.

## What Changes

1. `internal/web/routing.go`: a tiers-only policy answers status `live` with a `gate` summary (tiers, `cross_provider`, `hold_my_beer`, `review_launch`); a policy with routes and tiers carries the same `gate` beside its route status.
2. `ui/src/lib/board.ts` and `ModelRoutingPanel.svelte`: the `live` badge, the gate list, and the optional-routes note.
3. Spec delta for *Read-only dashboard model routing* and *Model tiers and effort bands policy*.
4. Go, Vitest and Playwright tests for a tiers-only policy, a policy with routes, and a missing policy.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** changing `ateam review route` or `review check` (they still fail closed on a tiers-only policy), editing the policy from the board, showing effort bands or `design_paths`.

## Definition of Done

- Go and Vitest tests cover tiers-only, routes, and missing policy; the Harness journey asserts the live-gate panel against a tiers-only fixture.
- `task ui:e2e` and `task verify` green; change archived per the Close rule.
