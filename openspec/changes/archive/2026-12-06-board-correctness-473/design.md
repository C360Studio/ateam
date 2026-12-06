# Design: board-correctness-473

Drafted by claude (opus, medium) with the read-only design skill, after the judge's send-back on PR #655 (track `design`: the URL check changes a webhook acknowledgment).

## Context

- `internal/state/state.go:2604` `MoveCard(id, column, agent string)` sets the agent only when non-empty (`:2613`); its one caller is `handleCardMove`, `internal/web/server.go:570`, decoding `moveRequest{Agent string "agent,omitempty"}` (`:545-549`).
- UI callers: column selects send the card's current agent (`ui/src/routes/+page.svelte:778`, `:1373-1374`); agent selects send `''` for Unassigned (`:791`, `:1385`). On non-2xx `moveCard` sets `errorMsg` but leaves the select showing the choice (`:337-339`), and discards the body.
- `state.go:1804` `UpsertCard` validates only the title, then replaces or appends. Callers: `handleCards` (`server.go:526`, error → 400 at `:533`) and the webhook (`internal/web/webhook.go:151-163`, any `state.Update` error → 500, nothing written, `200` with the card otherwise). Forge sync builds cards without `UpsertCard`.
- Card URLs render at `+page.svelte:585` (Current Ops PR link), `:853` (OpenSpec row PR link) and `:1355` (drawer). Svelte does not neutralise `javascript:` in `href`.
- `state.go:651` sends `handoffs` keyed `<agent>@<branch>` (`SetHandoff`, `:926-942`); each `Handoff` carries `updated_at` (`:484`). `ui/src/lib/board.ts:519` reads only `last_handoff`; defaults at `:610` (`None`), `:613`, `:614`.
- `state.go:662` `BoardSyncedAt time.Time 'omitempty'` never omits (struct), so `board.ts:468` `!state.board_synced_at` is never true against Go output; fixture `ui/src/lib/board.test.ts:375-387` omits the field.
- `+page.svelte:351-391` `createCard` has no in-flight guard; `:393-412` `syncForge` turns a non-2xx into `flashNotice` (3.5 s, `:416-420`); `ui/src/lib/dashboard.ts:17` throws `HTTP <status>` without the body. `writeError` sends `{"error": msg}` (`server.go:941-943`).
- `board.ts:727` `reqFull.includes(card.id.toLowerCase())` matches `GH-1` inside `GH-12`.

## Goals / Non-Goals

- Goals: every board write reports its real effect; Current Ops shows only recorded handoffs; card links are never script URLs; errors are visible.
- Non-goals: `webhook.go` source (PR #647); the benchmark panel and `runBenchmarks` (PR #646); validating forge-sync URLs at sync time; new endpoints, persistence, retries or configuration.

## Decisions

**D1. Clearing an agent (recommended: a).**
(a) `moveRequest.Agent` and `MoveCard`'s agent become `*string`: nil keeps, `""` clears, non-empty sets. On failure the UI re-renders the select from the stored card. Cost: two signatures, one caller. Blast radius: a scripted move sending `"agent": ""` now clears. Forecloses nothing.
(b) A separate `POST /api/cards/unassign`. Cost: new route and handler for one caller; adds surface the ladder rejects.
Adopter seam: clients omitting `agent` see no change; clients sending `""` get what the UI always claimed. Doing nothing keeps the 200-with-no-effect.

**D2. Where URLs are checked (recommended: a).**
(a) `UpsertCard` refuses a non-empty URL unless `url.Parse` gives scheme `http`/`https` and a non-empty host, before it touches `st.Cards`; and a UI `safeHref` (browser `URL`, same rule) gates all three link sites. Cost: one check, one helper. Blast radius: below (D3). Forecloses nothing.
(b) Drop the bad URL silently and keep the card. Cost: same; hides bad input and still needs `safeHref`.
(c) Render-time only. Cost: smallest; leaves bad data stored and served by `/api/state`.
Adopter seam: a client posting `javascript:` or schemeless links gets 400. Cached or forge-synced URLs bypass the write check, so `safeHref` is required either way.

**D3. Webhook acknowledgment for a bad URL (recommended: a).**
(a) Keep the existing path: a recognised delivery whose card URL fails D2 gets the existing 500 with no card update (today: 200 with the write). Cost: none in `webhook.go`. Blast radius: a forge retries a delivery that can never succeed; real forge `html_url`s are `https`, so only forged or broken payloads hit it.
(b) Map the URL error to 400 in the webhook. Cost: an error type plus a branch in `webhook.go`, which PR #647 is rewriting; conflicts with it.
(c) Write the card without the URL and answer 200. Cost: webhook-specific field stripping; reintroduces silent drop.
Adopter seam: forge delivery logs may show a 500 for a malformed payload. Doing nothing (no URL check) keeps storing script URLs.

**D4. Which handoff Current Ops shows (recommended: a).**
(a) For each worktree: the `handoffs` entry keyed `<wt.agent>@<branch>`; else, among entries whose `branch` equals the worktree branch, the newest `updated_at`, ties broken by key order; else `last_handoff` only when `handoffs` is absent and its branch matches (older cache); else none, shown as `no handoff recorded` for Done when and Checks, and for Constraints when no hold applies. Cost: one lookup function. Forecloses nothing.
(b) Exact key only. Cost: smaller; a worktree whose agent is not inferable from its branch shows no handoff though one exists.
Adopter seam: none; read-only display.

**D5. Errors (recommended: a).**
(a) A small reader takes `error` from a JSON body (falling back to `HTTP <status>`) for move, create, mode, sync and state load, shown in the existing error banner; sync non-2xx becomes an error; `board_sync_error`, `status_write_error`, `hold_scan_error` join the payload type and show as warnings. Stale-response checks stay as they are.
(b) Toasts per call. Cost: a notification component; rejected.

The remaining fixes take one option each: a `creatingCard` flag that returns early and disables submit; `omitzero` on `BoardSyncedAt` (Go ≥ 1.24; `go.mod` says 1.26); whole-ID matching with non-alphanumeric boundaries at `board.ts:727`, keeping keyword and `spec` matching.

## Risks / Trade-offs

- D3 trades a retried 500 for never storing a script URL; acceptable because valid forges never send one.
- `omitzero` also drops the zero field from `.ateam/state.json`; `time.Time` decodes absent as zero, so reads are unchanged.

## Migration Plan

No data migration: stored bad URLs stay but are not linked (D2). Integration: when PR #646 lands, merge `main` and drop "Benchmarks SHALL run on demand." from this change's copied scenario rather than restoring it; when PR #647 lands, merge `main` and keep its field patching and event filtering untouched (its cards still reach `UpsertCard`).

## Open Questions

None needs an owner ruling beyond D1-D5; each carries its recommendation.
