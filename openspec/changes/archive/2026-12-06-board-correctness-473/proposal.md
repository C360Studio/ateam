# Proposal: board-correctness-473
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:09a0c9e42734

## Track

`design`: URL rejection in UpsertCard changes the webhook acknowledgment outcome for a recognized delivery with an invalid card URL from 200 with a card write to the existing 500 error response without that card update. This change remains in the harness capability and touches no gate files. Options and premises: `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Choosing "Unassigned" clears the card's agent** (recommended). Today the board sends `agent: ""`, the server ignores it and answers 200, so the select shows "Unassigned" while the card keeps its agent. After this, an omitted `agent` keeps the assignee and an explicit `""` clears it, and a failed move puts the select back to the stored value. Anyone scripting `POST /api/cards/move` with `"agent": ""` now clears the agent. The other option, a separate "clear" endpoint, adds surface for one caller.
- **A card URL that is not `http(s)` is refused** (recommended): creating or upserting such a card answers 400 (the webhook path keeps its existing error handling), and the board links only `http(s)` URLs, so a `javascript:` URL already stored or synced is never clickable. The other option is to drop the URL silently and keep the card; it hides the bad input.
- **A webhook delivery carrying a bad card link fails instead of saving it** (recommended): the forge gets the same server error any failed webhook write already gets, and the card is not updated. The other options are a dedicated "bad request" answer for that case, which needs webhook changes the open webhook work is rewriting, or saving the card without its link, which hides the bad input.
- **Current Ops shows each worktree's own handoff**, read from the per-session `handoffs` map by `agent@branch` (else the newest one on that branch), and says `no handoff recorded` where it now invents "task verify green on a clean tree", "task verify" and "None".
- **Errors read as errors.** A failed sync, move, create, mode switch or state load shows the server's error text in the error banner, not a 3.5 s note; `board_sync_error`, `status_write_error` and `hold_scan_error` show as warnings.

## Why

#473 (whole-repository review `2026-11-28-7629666`): the board reports success for moves with no effect, ignores per-session handoffs, creates duplicate cards on a double submit, hides server errors, never shows "Forge merge status not synced", stores `javascript:` card links and links `GH-1` to text naming `GH-12`. #609 (PR #647) left link sanitising and rendering here; #565 (PR #646) removes the benchmark panel, so `runBenchmarks` is not touched.

## What Changes

1. `state.MoveCard` takes `agent *string` (nil keeps, `""` clears); `moveRequest.Agent` becomes `*string`.
2. `state.UpsertCard` refuses a non-empty URL without an `http`/`https` scheme and host.
3. `State.BoardSyncedAt` uses `omitzero`, so an unsynced board omits it and the UI's `unknown` merge status can show.
4. UI: `safeHref` for the three card-link sites; Current Ops reads `handoffs`; a `creatingCard` in-flight guard; server `error` bodies surfaced; sync failures and the three state error fields shown; whole-ID matching for requirement links.

## Scope & Non-Goals

- **In-bounds:** `internal/state/state.go`, `internal/web/server.go`, `ui/src/lib/board.ts`, `ui/src/lib/dashboard.ts`, `ui/src/routes/+page.svelte`, their tests, this change's spec delta.
- **Non-goals:** `internal/web/webhook.go` (PR #647 rewrites it; its cards reach the URL check through `UpsertCard`); `runBenchmarks` and the benchmark panel (#565); forge-sync URL validation beyond render-time `safeHref`; any other board redesign.

## Definition of Done

- A Go or Vitest test per defect with an independent expected value; mutation of `MoveCard`, the URL check, `omitzero`, `safeHref`, the handoff lookup and the ID matcher each shown as `detection`.
- `task verify`, `ateam doctor --check` green; change archived per the Close rule.
