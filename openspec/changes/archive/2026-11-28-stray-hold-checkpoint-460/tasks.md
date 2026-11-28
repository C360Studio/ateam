# Tasks: stray-hold-checkpoint-460

## 1. Approval

- [x] 1.1 Owner approves the proposal and design (`Approved-by: Coby Leuschke (2026-11-28) sha256:2f02f3ed459d`), written by claude on the owner's words relayed unchanged by the coordinator; the earlier quick-track approval at `sha256:00f5f80ae17f` was cleared after review round 1.

## 2. Implementation

- [x] 2.1 `pre-compact` records a `ScanHolds` error and still saves (premise: `internal/hook/hook.go:201-208` returns `Output{}, err` on `ScanShortcuts` and `ScanHolds` errors before `state.Update`; `:219-220` overwrites the cached list and clears `HoldScanError`; `:259` prints the count; `turn-end` at `:289-296` already records and keeps the cached list). Accept: `TestPreCompactSavesCheckpointDespiteStrayHold` (the issue's stray-marker repro: checkpoint context, `LastHandoff.AutoCompacted`, `HoldScanError` naming the line, cached list kept, constraints `holds unavailable, …`); `task mutate:check` detection against the base `hook.go` and against the constraints line printing the count.
- [x] 2.2 `Refresh` records `ScanHolds` and `ScanOpenSpecQueue` errors and still writes (premise: `internal/state/state.go:2583-2594` returns the `ScanHolds` and `ScanOpenSpecQueue` errors; `:2610-2612` overwrites and clears; callers `cmd/ateam/main.go:321,365,459,502`, `internal/mcpserver/server.go:303,510`, `internal/web/server.go:308,610`, `internal/web/webhook.go:144`, `cmd/ateam/reviewlaunch.go:543`, `state.go:2639`). Accept: `TestStateHandoffAndPickupSurviveStrayHold` (handoff exits 0 and writes, `HoldScanError` names the line, cached list kept, pickup exits 0 with `holds=unavailable` and the warning, `state holds` still exits 1); `task mutate:check` detection against the base `state.go` and against overwriting the cached list.
- [x] 2.3 Webhook keeps fail-closed (premise: `internal/web/webhook.go:165` computes `merge_allowed` from `len(st.Holds) == 0`, which turns true once `Refresh` no longer returns the scan error). Accept: `TestSecurityAndFailClosedProbes` probe 6 (clean tree answers `merge_allowed: true`; the issue's stray-marker repro and invalid UTF-8 answer 200 with `merge_allowed: false` and a non-empty `hold_scan_error`, added to the response because `active_holds` is the cached count while the error stands); `task mutate:check` detection with the scan-error term removed.
- [x] 2.4 Harness spec delta applied at archive; `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Review round 1

- [x] 3.1 Round-1 P2 (codex record at `0fd2092`, issue comment 7245064797): the change touches checkpoint durability and webhook acknowledgement, so it takes the design track. `design.md` is drafted with the design skill; `proposal.md` Track moves to `design`; the earlier approval is cleared and task 1.1 reopened. Accept: `task spec:check` passes and `spec:queue` prints the new digest for the owner.

## 4. Close

- [x] 4.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
