# Design: stray-hold-checkpoint-460

Drafted by claude (claude-opus-5-5, high) with the read-only design skill after review round 1 on PR #492 (codex record, issue comment 7245064797). That review found the change touches checkpoint durability and webhook acknowledgement, which puts it on the design track. The code at `0fd2092` already implements the recommended options below; this document asks the owner to rule on them.

## Context

All line numbers are at `0fd2092` unless they say `edff61e` (the base).

- `internal/hook/hook.go:200-203` (`pre-compact`) now scans shortcuts and holds and keeps both errors. At `edff61e:201-208` it returned `Output{}, err` before `state.Update`, so compaction ran with no auto-handoff.
- `internal/hook/hook.go:213-221` keeps the cached shortcuts and holds on an error and sets `HoldScanError`. `:256-260` makes the fallback auto-handoff's constraints read `holds unavailable`.
- `internal/hook/hook.go:137-152` (`session-start`) and `:292-301` (`turn-end`) already recorded `HoldScanError` and continued before this change. `turn-end` keeps the cached holds; `session-start` leaves them as loaded.
- `internal/state/state.go:2583-2593` (`Refresh`) collects `ScanHolds` and `ScanOpenSpecQueue` errors. `:2613-2619` keeps the cached values and joins the errors into `HoldScanError`. At the base, both errors were returned, so every caller failed: `cmd/ateam/main.go` handoff, pickup (via `RefreshWithBestEffortSync`, `state.go:2645`), prune, sync and snapshot; `internal/mcpserver/server.go:303,510`; `internal/web/server.go:308,610`; `internal/web/webhook.go:144`; `cmd/ateam/reviewlaunch.go:543`.
- `internal/state/state.go:3104` and `:3129` (`BuildPickupSummary`) print `holds=unavailable` and a `WARNING:` line whenever `HoldScanError` is set. `state.go:671` already serialises the field as `hold_scan_error`.
- `internal/web/webhook.go:144-147`: a `Refresh` error answers HTTP 500 before the card update at `:151-162`. At the base, a stray hold line took that path, so the signed delivery's card update was lost. Now `Refresh` succeeds, the card updates, and `:166` gives `merge_allowed` = no active holds and no scan error. `:173` adds `hold_scan_error` to the response.
- `merge_allowed` has no reader in this repository (grep over Go, TS, Svelte and Markdown outside archives). It is informational for whoever reads the delivery response.
- Still fail-closed: `ateam state spec-check` (`internal/state/openspec.go:621-699`) and `ateam state holds` (`cmd/ateam/main.go:242-249`).

## Goals / Non-Goals

- **Goals:** a stray or unreadable hold line never costs a checkpoint or an explicit handoff; every state reader can tell that hold status is unavailable; no path answers "merge allowed" on a scan it could not finish.
- **Non-Goals:** changing `ScanHolds`; making `spec-check` lenient; the UI's display of the error; shortcut and spec scan errors in `Refresh`.

## Decisions

### D1. The checkpoint before compaction after a failed scan

- **A (recommended, implemented): save anyway.** Keep the cached lists, record the Hold error, and mark the hold count unavailable in the auto-save. Cost: about 15 lines. Blast radius: the pre-compact branch only. Forecloses nothing; the checkpoint is the same record as on a clean tree.
- **B: keep returning the error (base).** Costs nothing, but every compaction in that checkout loses its checkpoint until someone fixes the file. That is the defect.
- **C: save, but empty the hold list.** Pickup would report zero holds, which the existing pickup scenario forbids.
- **Adopter seam:** nothing to do. A repository with a stray line now gets a checkpoint and a pickup warning; a clean repository sees no change.

### D2. Handoff, pickup, prune, the board and MCP pickup after a failed scan

- **A (recommended, implemented): record and continue,** as `session-start` and `turn-end` already do; keep the cached holds and queue. Cost: about 12 lines in `Refresh`. Blast radius: every `Refresh` caller (Context). Forecloses using `Refresh` as a validator, which stays `spec-check`'s job.
- **B: continue only in the writing commands (handoff, prune)** and keep failing pickup, the board and MCP. Every reader would need its own error branch, and pickup, the command that should explain the problem, still could not run.
- **Adopter seam:** a script that treated a failing `ateam state pickup` as "the tree has a stray hold" must read `hold_scan_error`, or run `ateam state spec-check`, which still fails.

### D3. The signed webhook's answer while the scan is unavailable

- **A (recommended, implemented): acknowledge.** Answer 200, apply the card update, report merge not allowed, and include the scan error. Cost: 2 lines. Blast radius: the webhook response body. Forecloses nothing: no in-repo reader uses `merge_allowed`, and it stays false.
- **B: keep answering 500 before the card update.** It keeps the old acknowledgement, but the board drops every forge event until someone fixes the file, and the forge records a failed delivery for a problem the forge did not cause. Nothing replays the event. I did not check either forge's retry policy; nothing in this repo relies on one.
- **Adopter seam:** a receiver that read a 500 as "holds unknown" now gets 200 with `merge_allowed: false` and a non-empty `hold_scan_error`. Doing nothing still leaves it fail-closed, because `merge_allowed` is false either way.

### D4. Cached holds while a scan error stands

- **A (recommended, implemented): keep the last good list,** as `turn-end` does; every count display says unavailable (`state.go:3104`). The webhook's `active_holds` is that cached count, which is why `hold_scan_error` travels with it.
- **B: empty the list.** It reads as "no holds" to anything that ignores the error field.

## Risks / Trade-offs

- A cached count can go stale while the error stands. Every display either says unavailable or carries the error next to the count.
- After D3, a stray line no longer stops anything except `spec-check` and `state holds`. The pull request gate still catches it through `task verify`.

## Migration Plan

None: no stored format changes. `hold_scan_error` already exists in `.ateam/state.json`, and the webhook field is new and additive.

## Open Questions

- None beyond D1–D4. Approving accepts the recommended option of each; naming B on D3 would put the 500 answer back and restore the base test probe.
