# Tasks: board-correctness-473

## 1. Approval

- [x] 1.1 Judge approves the proposal and design under hold_my_beer at sha256:e58ba93354d4 (D1(a)-D5(a)).

## 2. Implementation

- [x] 2.1 Move clears the agent (premise: `MoveCard`, `internal/state/state.go:2604`, sets only a non-empty agent; its one caller is `handleCardMove`, `internal/web/server.go:570`; the UI sends `''` from `ui/src/routes/+page.svelte:791` and `:1385`). Accept: `MoveCard(id, col, nil)` keeps the agent, `&""` clears it; the select shows the stored agent again after an unsuccessful move.
- [x] 2.2 URL scheme check in `UpsertCard` (`internal/state/state.go:1804`; callers `handleCards`, `internal/web/server.go:526`, and the webhook, `internal/web/webhook.go:151-163`, whose Update error stays the existing 500, design D3). Accept: `javascript:`, `data:`, schemeless and hostless URLs refused; empty URLs and http/https URLs with a nonempty host accepted; bare `http://` and `https://` rejected; `POST /api/cards` answers 400.
- [x] 2.3 `BoardSyncedAt` `omitzero` (`internal/state/state.go:662`). Accept: an unsynced state's JSON has no `board_synced_at`; the fixture at `ui/src/lib/board.test.ts:375-387` is the Go output.
- [x] 2.4 UI: `safeHref` at `+page.svelte:585`, `:853`, `:1355`; Current Ops reads `handoffs` by `agent@branch` with `no handoff recorded` (`ui/src/lib/board.ts:519-614`); `createCard` in-flight guard; server error bodies in `moveCard`, `createCard`, `updateMode`, `syncForge`, `dashboard.ts`; `board_sync_error`, `status_write_error`, `hold_scan_error` typed and shown; whole-ID matching at `board.ts:727`. Accept: Vitest per behaviour.
- [x] 2.5 Evidence: mutations (`task mutate:check` for Go; `cp` + SHA-256 for TypeScript) with outcomes; generated-check decision; `task verify`, `ateam doctor --check`.
  Evidence at the implementation commit (merged with `main` after #646): `task verify` exit 0 on a clean tree (a first run failed only `TestCLISubcommands` on hook latency 188960 us under parallel test load; that test alone passed, and the full rerun passed); `go run ./cmd/ateam doctor --check` exit 0, `passed: true`.
  Tests: `TestMoveCardAgentOmittedKeepsEmptyClears`, `TestUpsertCardURLScheme`, `TestBoardSyncedAtOmittedUntilSynced` (`internal/state/board_card_test.go`); `TestCardWritesReportTheirEffect` (`internal/web/server_test.go`: 400 for a `javascript:` card, omitted vs `""` agent over HTTP, design D3's signed webhook 500 with no script URL stored); Vitest: `safeHref`, Current Ops handoff selection and `no handoff recorded`, legacy `last_handoff` fallback, whole-ID requirement links (`board.test.ts`), `responseError` and the state loader's error text, one in-flight card create (`dashboard.test.ts`).
  Mutations, Go (`task mutate:check`, overlay on `internal/state/state.go`): MoveCard ignoring `""` → `detection`; URL check without the host test → `detection`; `omitzero` → `omitempty` → `detection`. TypeScript (`cp` + SHA-256, restored hash matched each time): `safeHref` without the scheme test, no exact-slot lookup, first instead of newest same-branch handoff, invented `done_when` default restored, no legacy fallback, `includes` instead of whole-ID, no in-flight guard, `responseError` ignoring the body → each `detection` (mutant run 1 failed, after-run passed).
  Generated checks: not used; examples suffice. The URL rule is one conjunction (scheme in {http, https} and a host) delegated to `net/url` and the WHATWG `URL` parser; the examples cover each class: empty, http, https with port, `javascript:` in two cases, `data:`, protocol-relative, schemeless, bare `http://`/`https://`, another scheme, and a refused replace leaving the stored card. Handoff selection has three ordered rules, each exercised with a competing candidate that a wrong order would pick. Whole-ID matching is checked at a trailing digit, a leading letter and both clean boundaries.
  Not covered: page wiring in `+page.svelte` (select restore after an unsuccessful move, the warning banners, sync errors in the error banner) has no DOM test harness in `ui/`; adding one is a new dependency. `svelte-check` passes.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
