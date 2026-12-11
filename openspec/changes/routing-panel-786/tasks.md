# Tasks: routing-panel-786

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1, D2, D4: `readModelRouting` answers `live` with a `gate` summary for a tiers-only policy and adds `gate` beside eligible/blocked when tiers are declared (premise: `internal/web/routing.go:55-57`, the `!policy.HasRoutes()` branch returning `unconfigured`). Accept: `TestModelRoutingStates` tiers-only, routes-with-tiers and absent cases, with literal expected tiers and defaults.
- [ ] 2.2 D1-D3: `ModelRoutingPanel.svelte` renders the `live` badge, the gate list and the optional-routes note; `board.ts` types the new fields (premise: `ui/src/lib/ModelRoutingPanel.svelte:6-12,41-43`). Accept: Vitest cases for live, routes with tiers, and unconfigured.
- [ ] 2.3 Harness journey in `ui/e2e/` asserts "Live gate", a tier model and "Routes are optional. This policy configures none." against a tiers-only fixture policy, and no "Not configured". Generated checks are not used: the inputs are three policy shapes the issue names, with no interacting grammar, law or history.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge on the coordinator's message.
