# Tasks: agy-disabled-bucket-804

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md`. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Parse a disabled bucket (premise `internal/usage/antigravity.go:76-88` requires `remaining_fraction` and `reset_time` on every bucket; `internal/usage/usage.go:22-29` `Window` has no disabled field). Accept: a test on recorded agy 1.6.1 output, with expected values copied by hand, gets four windows, the last disabled with no figure and no reset time; `TestParseAntigravityRejectsMalformed` still rejects every case, plus `disabled: false` with no `reset_time` and a non-boolean `disabled`; mutants dropping the disabled branch and keeping its figure are `detection`.
- [ ] 2.2 Show it (premise `ui/src/lib/usage.ts:82-97` gives `unknown` and `reset unknown` for a window with neither value; `ui/src/lib/UsagePanel.svelte:54-57` always prints the reset). Accept: Vitest shows `disabled`, no `%`, no `unknown` and no reset text for that window, even if a figure is present; the other windows are unchanged.
- [ ] 2.3 Browser journey (premise `ui/e2e/usage/agy-usage.json` has no disabled bucket). Accept: `task ui:e2e` shows the disabled window and the other three figures from the real server.
- [ ] 2.4 `task verify` and `ateam doctor --check` green; evidence and the generated-checks decision recorded here.

## 3. Close

- [ ] 3.1 After the approving review record, archive this change in a document-only commit.
