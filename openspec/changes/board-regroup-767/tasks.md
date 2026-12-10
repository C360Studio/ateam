# Tasks: board-regroup-767

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md` and `design.md`. Hold: OPEN-Q proposal awaits owner approval

## 2. Layout

- [ ] 2.1 Status bar (D5): replace the title block (premise `ui/src/routes/+page.svelte:402-451`) with repo switcher, `+ Repo`, four count buttons, sync age, per-forge Sync (moved from `:639-653`) and settings; `statusCounts` and `syncAge` in `ui/src/lib/board.ts`. Accept: Vitest literals for counts (unfiltered) and sync age (`not synced` when absent).
- [ ] 2.2 Tabs (D2, D3): tablist Needs you, Work, Specs, Harness replacing `:592-621`; arrow/Home/End keys, roving tabindex; a count selects and focuses its tab. Accept: Playwright journey from the keyboard.
- [ ] 2.3 Needs you: `GatesPanel` (`:590`) and Running now (Current Ops list `:470-534`, with the checkout chip `:477-481`). Work: board, table (Board/Table toggle), filters, New card (`:623-800`). Specs: changes with Approve, queue, requirements collapsed (`:801-1004`). Harness: `ModelRoutingPanel`, `UsagePanel` (`:467-468`), tokens (D7), shortcut inventory (`:1005-`). Accept: a journey visits each tab and finds one heading per moved panel.
- [ ] 2.4 Session drawer (D4): `drawerOpsId` beside `drawerCardId`/`drawerReqId` (premise `:66-67,1259-1511`); Selected Session Context (`:536-587`) moves into it; Details button per row with `data-focus-key`. Accept: journey opens and closes the drawer, focus returns to the row, agent-written region inside the drawer.
- [ ] 2.5 Done collapsed (D6) in board and table, `Show done (N)`. Accept: Vitest on the column list helper; journey toggles it.
- [ ] 2.6 Narrow (premise `:1959-1961`): below 1000px one column, empty columns header-only. Accept: journey at 760px.

## 3. Spec and tests

- [ ] 3.1 Spec delta: ADDED *Board status bar and tabs*; MODIFIED *Read-only owner gates and judge rulings on the board* (premise `openspec/specs/harness/spec.md:2478`). Accept: `task spec:check`.
- [ ] 3.2 Update the five journeys in `ui/e2e/board.spec.ts` (premise `:8,12-16`) and `tokens.spec.ts`/`usage.spec.ts` for the new tabs; new journeys cite the new Requirement. Accept: `task ui:e2e`, `task test:spec`.
- [ ] 3.3 Mutation evidence (protocol § 3): counts following the filters; Done shown by default; arrow key not wrapping; drawer not returning focus. Accept: outcomes recorded in the PR.

## 4. Close

- [ ] 4.1 `task verify`, `task ui:e2e`, `ateam doctor --check` green; evidence in the PR.
- [ ] 4.2 After the approving review record, archive this change in a document-only commit and hand off `holding`.
