# Tasks: usage-panel-744

## 1. Approval

- [x] 1.1 Owner approves `proposal.md` and `design.md`. Done: judge approval at sha256:5c0ca78dab6c under hold-my-beer (PR #754 comment 7534932066).

## 2. Panel

- [x] 2.1 `ui/src/lib/usage.ts`: `UsageReport`/`UsageHost`/`UsageWindow` types mirroring `internal/usage/usage.go:22-46`; pure functions for window label, figure, reset and host rows (D3–D5), and a loader built like `createDashboardLoader` (premise `ui/src/lib/dashboard.ts:136-165`) whose state is the latest report or the latest request error, never both (D4(b)); ages via `relativeAge` (premise `ui/src/lib/board.ts:859-867`). Accept: Vitest examples from design § Testing with literal expectations, citing the new Requirement.
- [x] 2.2 `ui/src/lib/UsagePanel.svelte` in the `ModelRoutingPanel` pattern (premise `ui/src/lib/ModelRoutingPanel.svelte:15-46`), rendered under it (premise `ui/src/routes/+page.svelte:458`), with the 60 s visible-only refresh and `now` tick (D2), cleaned up on destroy; the scheduling sits in a plain function in `usage.ts` taking the timer, document and fetch so tests drive it. Accept: Vitest event sequences from design § Testing with literal request counts (mount, visible tick, hidden ticks, visible return, destroy, out-of-order reply); `svelte/server` render test (premise `ui/src/lib/SessionFacts.test.ts:1-3`) asserts the four hosts in order, `observed format` on Codex and no `%` on an unknown host; `task ui:check` green.
- [x] 2.3 Playwright journey per D6: fixture `agy` script and `CODEX_HOME` fixture, with `serverEnv` (premise `ui/e2e/fixtures.ts:16-26`) prefixing PATH with the fake `agy` directory for every journey and keeping HOME isolated, and `CODEX_HOME` at the recorded fixture for the usage journey. Accept: `task ui:e2e` green, the usage journey asserts the D6 list, and every existing journey passes with the fake `agy` first on PATH.
- [x] 2.4 Spec delta in `specs/harness/spec.md`; every new test cites it. Accept: `task test:spec` and `task spec:check` green.
- [x] 2.5 Mutation evidence (protocol § 3, `cp` + SHA-256): missing figure rendered as `0%`; previous report kept after a request error; no load on becoming visible; interval left running after destroy; stability label dropped. Accept: each outcome recorded in the PR. Done: five `detection`s, each restore SHA-256 matched; records in PR #754.

## 3. Close

- [x] 3.1 `task verify`, `task ui:e2e` and `ateam doctor --check` green; evidence in the PR description. Done: green at a1a1875; evidence in PR #754.
- [x] 3.2 After the approving review record, archive this change in a document-only commit and hand off `holding`. Done: archived after the approving record (codex (gpt-6-astra, medium), APPROVE at a610ed3, PR #754 comment 7535430960); the coordinator released the PR to arm directly.
