# Tasks: stray-hold-checkpoint-460

## 1. Approval

- [x] 1.1 Owner approves the proposal (`Approved-by: Coby Leuschke (2026-11-28) sha256:00f5f80ae17f`), written by claude on the owner's words relayed unchanged by the coordinator.

## 2. Implementation

- [ ] 2.1 `pre-compact` records a `ScanHolds` error and still saves (premise: `internal/hook/hook.go:201-208` returns `Output{}, err` on `ScanShortcuts` and `ScanHolds` errors before `state.Update`; `:219-220` overwrites the cached list and clears `HoldScanError`; `:259` prints the count; `turn-end` at `:289-296` already records and keeps the cached list). Accept: a hook test with the issue's stray-marker repro asserting `LastHandoff.AutoCompacted`, a non-empty `HoldScanError`, and the constraints line; `task mutate:check` detection against the base `hook.go`.
- [ ] 2.2 `Refresh` records `ScanHolds` and `ScanOpenSpecQueue` errors and still writes (premise: `internal/state/state.go:2583-2594` returns the `ScanHolds` and `ScanOpenSpecQueue` errors; `:2610-2612` overwrites and clears; callers `cmd/ateam/main.go:321,365,459,502`, `internal/mcpserver/server.go:303,510`, `internal/web/server.go:308,610`, `internal/web/webhook.go:144`, `cmd/ateam/reviewlaunch.go:543`, `state.go:2639`). Accept: `ateam state handoff --goal …` with the issue's stray-marker repro writes the handoff, exits 0 and pickup shows `holds=unavailable`; `task mutate:check` detection against the base `state.go`.
- [ ] 2.3 Webhook keeps fail-closed (premise: `internal/web/webhook.go:165` computes `merge_allowed` from `len(st.Holds) == 0`, which turns true once `Refresh` no longer returns the scan error). Accept: a webhook test with the issue's stray-marker repro asserting `merge_allowed: false`; `task mutate:check` detection with the scan-error term removed.
- [ ] 2.4 Harness spec delta applied at archive; `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
