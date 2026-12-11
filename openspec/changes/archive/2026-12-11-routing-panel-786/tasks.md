# Tasks: routing-panel-786

## 1. Approval

- [x] 1.1 Proposal approved by judge.

## 2. Implementation

- [x] 2.1 D1, D2, D4: `readModelRouting` answers `live` with a `gate` summary for a tiers-only policy and adds `gate` beside eligible/blocked when tiers are declared (premise: `internal/web/routing.go:55-57`, the `!policy.HasRoutes()` branch returning `unconfigured`). Accept: `TestModelRoutingStates` tiers-only, routes-with-tiers and absent cases, with literal expected tiers and defaults.
- [x] 2.2 D1-D3: `ModelRoutingPanel.svelte` renders the `live` badge, the gate list and the optional-routes note; `board.ts` types the new fields (premise: `ui/src/lib/ModelRoutingPanel.svelte:6-12,41-43`). Accept: Vitest cases for live, routes with tiers, and unconfigured.
- [x] 2.3 Harness journey in `ui/e2e/` asserts "Live gate", a tier model and "Routes are optional. This policy configures none." against a tiers-only fixture policy, and no "Not configured". Generated checks are not used: the inputs are three policy shapes the issue names, with no interacting grammar, law or history.

### Evidence

- `TestModelRoutingLiveGate` (`internal/web/routing_test.go`): absent policy (`unconfigured`, no gate), tiers-only with switches omitted (`live`, literal gate with `review_launch` `manual`, both switches false), tiers-only with switches set, routes and tiers (`eligible` with route cards and gate), routes only (no gate); each on `/api/model-routing` and `/api/state`. `TestModelRoutingStates` tiers-only case now expects `live` and the optional-routes sentence.
- Mutation (`task mutate:check`, overlay): M1 tiers-only branch returns `unconfigured` as on `main`, `detection` (`status = unconfigured, want live`); M2 no `manual` default, `detection` (`"review_launch":""`); M3 no gate beside routes, `detection` (`gate = null`).
- Vitest (`ModelRoutingPanel.test.ts`): live, routes with tiers, missing policy. Mutant (`cp` backup, SHA-256 matched after restore): gate block hidden for `live`, `detection` (`expected … to contain 'Merge gate'`).
- Journey `e2e/routing.spec.ts` against the tiers-only `e2e/repo/.agents/review-policy.json`: passes (`task ui:e2e`, 24 passed); against a binary built with M1 (`go build -overlay`, `ATEAM_E2E_BINARY`), fails `Expected: "Live gate" Received: "Not configured"`.

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge on the coordinator's message.
