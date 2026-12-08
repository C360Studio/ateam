# Tasks: usage-panel-744

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md` and `design.md`. Hold: OPEN-Q proposal awaits owner approval

## 2. Panel

- [ ] 2.1 `ui/src/lib/usage.ts`: `UsageReport`/`UsageHost`/`UsageWindow` types mirroring `internal/usage/usage.go:22-46`; pure functions for window label, figure, reset and host rows (D3–D5), and a loader built like `createDashboardLoader` (premise `ui/src/lib/dashboard.ts:136-165`) that keeps the last good report when a refresh errors (D4); ages via `relativeAge` (premise `ui/src/lib/board.ts:859-867`). Accept: Vitest examples from design § Testing with literal expectations, citing the new Requirement.
- [ ] 2.2 `ui/src/lib/UsagePanel.svelte` in the `ModelRoutingPanel` pattern (premise `ui/src/lib/ModelRoutingPanel.svelte:15-46`), rendered under it (premise `ui/src/routes/+page.svelte:458`), with the 60 s visible-only refresh and `now` tick (D2), cleaned up on destroy. Accept: `svelte/server` render test (premise `ui/src/lib/SessionFacts.test.ts:1-3`) asserts the four hosts in order, `observed format` on Codex and no `%` on an unknown host; `task ui:check` green.
- [ ] 2.3 Playwright journey per D6: fixture `agy` script and `CODEX_HOME` fixture, wired through `serverEnv` (premise `ui/e2e/fixtures.ts:16-26`) for the usage journey only. Accept: `task ui:e2e` green and the journey asserts the D6 list.
- [ ] 2.4 Spec delta in `specs/harness/spec.md`; every new test cites it. Accept: `task test:spec` and `task spec:check` green.
- [ ] 2.5 Mutation evidence (protocol § 3, `cp` + SHA-256): missing figure rendered as `0%`; kept readings dropped on refresh failure; stability label dropped. Accept: each outcome recorded in the PR.

## 3. Close

- [ ] 3.1 `task verify`, `task ui:e2e` and `ateam doctor --check` green; evidence in the PR description.
- [ ] 3.2 After the approving review record, archive this change in a document-only commit and hand off `holding`.
