# Design: board-regroup-767

## Context

Opened in this run at `de7c451`:

- `ui/src/routes/+page.svelte` (2,472 lines) renders one page: header with title, tagline, repo switcher and settings `:402-451`; banners `:453-465`; `ModelRoutingPanel` and `UsagePanel` `:467-468`; Current Ops `:469-588`, whose second card, Selected Session Context (`:536-587`), is always expanded and holds the context grid, `SessionFacts` `:580` and `RunTokens` `:582`; `GatesPanel` `:590`; a three-button tab bar (Board View, Table View, OpenSpec) with `aria-pressed` `:592-621`; filters, per-forge Sync buttons and New Card `:623-660`; `<main>` with board `:664`, table `:718` and OpenSpec `:801` views. The OpenSpec view holds in-flight changes with the Approve buttons, canonical requirements (`:892`), the queue (`:960`) and the shortcut inventory (`:1005`).
- `:56` `activeTab` is `'board' | 'table' | 'openspec'`; `:104` `gates = ownerGates(cards, sessions, spec.changes)`; `:187` `loadDashboard` already calls `loadSpecPanel()` on every load, so a proposal awaiting approval reaches the gates without opening the OpenSpec tab (#741 D1).
- `:1259-1511` the side drawer is one `<dialog>` with `use:openModal` showing a card (`drawerCardId`) or a requirement (`drawerReqId`); `ui/src/lib/modal.ts:4-28` returns focus to the opener, or to the first element sharing its `data-focus-key` when the opener re-rendered.
- `:1959-1961` `.kanban-grid` is six columns of `minmax(220px, 1fr)` at every width; the page has no `@media` rule today. Sibling #766 (PR #776, ordered first) adds a 1100px rule stacking Current Ops' two cards and styles `GatesPanel`.
- `ui/src/lib/board.ts:233` `board_synced_at` is already in the state; `:250-257` `BOARD_COLUMNS` (six, Done last); `:605` `buildOpsItems`; `:878-886` `relativeAge`; `:939` `ownerGates`.
- `ui/e2e/board.spec.ts`: five journeys; `:8` asserts the `Universal Agentic Harness & PM Board` heading and `:12-16` the `Table View` button's `aria-pressed`; the others use `+ New Card`, column regions and the Gates region, which keep their names.
- `openspec/specs/harness/spec.md:2478` places the Gates panel "below Current Ops"; `:531,550,574,2409,2565` name Current Ops and `:560` the OpenSpec tab.

## Goals / Non-Goals

**Goals:** the first screen answers "what needs me and what is running" at 1600px and at 760px; every fact shown today stays reachable.

**Non-goals:** new data or API; grouping by milestone; restyling panels; the `/runs` view.

## Decisions

**D1. One pull request.** (a) *Recommended:* one PR, one commit per step (status bar, tabs, drawer, Done, narrow, journeys). Cost: a larger review of mostly moved markup. (b) Split tabs from drawer and narrow layout: both rewrite `:469-660` and the same journeys, so the second PR reworks the first's lines. *Adopter seam:* none.

**D2. Tabs follow the WAI-ARIA tabs pattern.** (a) *Recommended:* `role="tablist"`, `tab` with `aria-selected` and `aria-controls`, `tabpanel`; roving `tabindex`; ArrowLeft/Right wrap, Home/End; selection follows focus. A status-bar count selects its tab and focuses it. About 25 lines. (b) Keep `aria-pressed` toggle buttons: no keyboard model beyond Tab, and screen readers do not announce tabs. Forecloses nothing.

**D3. The selected tab is not remembered.** (a) *Recommended:* always open on Needs you, as #767 asks. (b) A `#work`-style URL hash: about 10 lines and a `hashchange` listener, unrequested. (a) leaves (b) open.

**D4. Session context opens in the existing drawer.** (a) *Recommended (judge ruling wording, PR #777 comment 7586029435):* "Use one session ID for the existing drawer. Details on a Running now row opens that session. The linked worktree action in the card drawer also opens that session in the drawer. Close returns focus to the originating control when available." So `selectedOpsId` (`:64`) becomes the drawer's session id, a third kind beside `drawerCardId` and `drawerReqId`, and its first-row fallback (`:108`) is removed for drawer selection. Today the card drawer's `Focus in Current Ops ↑` (`:1421-1427`) calls `selectOpsFromDrawer` (`:143-146`), which selects the session and closes the card drawer because context is on the page; once context lives in the drawer that close would hide the destination, so it opens the session in the drawer instead. The drawer renders the existing context grid, `SessionFacts` and `RunTokens` unchanged; each Details button carries `data-focus-key="ops:<id>"`, so `modal.ts` returns focus to the opener, or to its key when re-rendered. The agent-written fence is inside `SessionFacts` and moves with it. (b) Expand a row in place: keeps the long page #767 removes. (c) A second dialog: duplicates `:1259-1275`.

**D5. Status counts ignore the Work filters.** (a) *Recommended:* a `statusCounts(cards, gates)` helper in `board.ts`: need you = `gates.length`; in progress, in review, blocked = cards in those columns. (b) Follow `filtered`: the bar would change as you type. The current checkout's `branch@head` and dirty dot (`:477-481`) move to the Running now header; Sync keeps one button per configured forge, moved into the bar. Sync age (judge wording): "Display not synced for an absent timestamp and format a present timestamp with board.ts's existing relativeAge" (`ui/src/lib/board.ts:878-886`); no second age formatter.

**D6. Done collapsed in Board and Table.** (a) *Recommended:* one `showDone` toggle, off by default, labelled `Show done (N)`; when off the board renders five columns and the table omits done rows; the column filter set to Done shows them regardless. (b) Board only: the table stays 100 rows long.

**D7. Tokens for every worktree on Harness.** (a) *Recommended (judge ruling wording):* "When Tokens by worktree is expanded on Harness, mount one RunTokens panel. Give it the worktree paths and use its existing loader and refresh cycle once for the whole report. Label each worktree and render its existing tokenRows. In the session drawer, pass only that session's path." `/api/tokens` already returns every worktree, so `RunTokens` (`ui/src/lib/RunTokens.svelte:7-27`) takes `paths` instead of `path` and maps each through `tokenRows` (`ui/src/lib/tokens.ts:78`): one request a minute while open, as the drawer makes. (b) One `RunTokens` per worktree: fetches the same report N times a minute. (c) Drawer only, with a pointer on Harness: departs from #767's Harness bullet.

**D8. Spec keeps its names.** (a) *Recommended:* the new Requirement defines Running now as the Current Ops list and Specs as the OpenSpec tab; only the Gates Requirement is MODIFIED (position). (b) Rename across five Requirements: about 80 lines of spec delta for no behaviour change.

Panels kept unchanged: `GatesPanel`, `UsagePanel`, `ModelRoutingPanel`, `SessionFacts`, the OpenSpec change, requirement, queue and shortcut blocks: moved, not rewritten; `RunTokens` changes only to take a list of paths (D7). The title and tagline go; the `+ Repo` link and settings button move into the bar.

Narrow layout: below 1000px `.kanban-grid` becomes one column and a column with no cards renders its header only.

## Risks / Trade-offs

- [#766 edits the same region] → it is ordered first; merge `main` after it lands and keep its `GatesPanel` card and ops-row wrapping.
- [A fact lost in the move] → Tasks 2.x each list the blocks they move; a journey visits every tab and checks one heading per moved panel.
- [Hidden panels still poll] → `UsagePanel` and `RunTokens` refresh only while mounted and visible; Harness panels mount only on the Harness tab, so usage stops polling off it. Acceptable: it refreshes at once on return.

## Migration Plan

UI only, embedded in the binary; no data migration. Rollback is reverting the PR.

## Open Questions

None beyond the decisions above; each needs the owner's ruling through the proposal approval.
