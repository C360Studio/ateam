# Tasks: board-correctness-473

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Move clears the agent (premise: `MoveCard`, `internal/state/state.go:2604`, sets only a non-empty agent; its one caller is `handleCardMove`, `internal/web/server.go:570`; the UI sends `''` from `ui/src/routes/+page.svelte:791` and `:1385`). Accept: `MoveCard(id, col, nil)` keeps the agent, `&""` clears it; the select shows the stored agent again after an unsuccessful move.
- [ ] 2.2 URL scheme check in `UpsertCard` (`internal/state/state.go:1804`; callers `handleCards`, `internal/web/server.go:526`, and the webhook, `internal/web/webhook.go:151-163`, whose Update error stays the existing 500, design D3). Accept: `javascript:`, `data:`, schemeless and hostless URLs refused; empty URLs and http/https URLs with a nonempty host accepted; bare `http://` and `https://` rejected; `POST /api/cards` answers 400.
- [ ] 2.3 `BoardSyncedAt` `omitzero` (`internal/state/state.go:662`). Accept: an unsynced state's JSON has no `board_synced_at`; the fixture at `ui/src/lib/board.test.ts:375-387` is the Go output.
- [ ] 2.4 UI: `safeHref` at `+page.svelte:585`, `:853`, `:1355`; Current Ops reads `handoffs` by `agent@branch` with `no handoff recorded` (`ui/src/lib/board.ts:519-614`); `createCard` in-flight guard; server error bodies in `moveCard`, `createCard`, `updateMode`, `syncForge`, `dashboard.ts`; `board_sync_error`, `status_write_error`, `hold_scan_error` typed and shown; whole-ID matching at `board.ts:727`. Accept: Vitest per behaviour.
- [ ] 2.5 Evidence: mutations (`task mutate:check` for Go; `cp` + SHA-256 for TypeScript) with outcomes; generated-check decision; `task verify`, `ateam doctor --check`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
