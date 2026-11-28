# Proposal: stray-hold-checkpoint-460
Approved-by: Coby Leuschke (2026-11-28) sha256:2f02f3ed459d

## Track

`design` (moved from `quick` after review round 1 on PR #492). The change alters checkpoint durability, because the auto-save before compaction now persists after a failed scan, and webhook acknowledgement, because a signed delivery now gets 200 with its card update instead of a 500. `design.md` lays out the options. The owner's earlier approval at `sha256:00f5f80ae17f` covered the `quick` proposal only.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A stray `Hold:` line, or a `tasks.md` that cannot be read, no longer stops a handoff, a pickup, prune, the board, MCP pickup or the checkpoint saved before compaction.** Each saves as usual and the pickup line shows holds as unavailable with a warning naming the file and line, as session start already does. `spec:check` still fails on it, so a pull request cannot land with one.
- **While hold status is unavailable, a signed forge webhook is acknowledged, its board card is updated, and the answer says merging is not allowed and why.** Today it answers with an error and drops the card update; neither answer ever says yes on a scan it could not finish.
- **A failed hold scan keeps the last good list of holds in the cache instead of emptying it**, as the end-of-turn hook already does; every display of the count says unavailable while the error stands.
- **The checkpoint before compaction also survives a failed shortcut scan**, keeping the last good shortcut list, as session start does. Its auto-saved constraints line says the hold count is unavailable instead of printing a number.

## Why

#460, from the whole-repository review at `review/whole/2026-11-28-7629666`. `pre-compact` returns its error on a `ScanHolds` or `ScanShortcuts` failure (`internal/hook/hook.go:201-208`), so compaction proceeds with no auto-handoff. `Refresh` returns the same error (`internal/state/state.go:2579-2594`), so `ateam state handoff`, `state pickup`, `prune`, the board and MCP pickup all fail. One sentence like `Note for reviewers. Hold: see #12` outside a task blocks them all.

## What Changes

1. `pre-compact`: a `ScanHolds` error sets `HoldScanError` and keeps cached holds; a `ScanShortcuts` error keeps cached shortcuts; the save proceeds. The fallback goal's constraints read `holds unavailable` when the error is set.
2. `Refresh`: a `ScanHolds` or `ScanOpenSpecQueue` error sets `HoldScanError` (joined as session start does) and keeps the cached value; other errors still fail.
3. Webhook: `merge_allowed` is false while `HoldScanError` is set.
4. Harness spec delta: the compaction and pickup-warning scenarios, and the webhook scenario.

## Scope & Non-Goals

- **In-bounds:** `design.md`, `internal/hook/hook.go`, `internal/state/state.go` (`Refresh`), `internal/web/webhook.go`, their tests, the harness spec delta.
- **Non-goals:** `spec:check` and `state holds`, which stay fail-closed; `ScanHolds` itself; shortcut and spec scan errors in `Refresh`, which still fail (no reported case); the UI's display of the error.

## Definition of Done

- Tests: pre-compact with a stray Hold saves `LastHandoff.AutoCompacted` and records the error; `state handoff` with a stray Hold writes the handoff and exits 0; the webhook reports `merge_allowed: false` with a stray Hold; each shown able to fail with `task mutate:check`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
