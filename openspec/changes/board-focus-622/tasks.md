# Tasks: board-focus-622

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1: on close, focus the connected opener; otherwise focus its connected keyed replacement; if neither exists, focus the board's main region (made programmatically focusable with tabindex=-1) (premise: `ui/src/lib/modal.ts:5-11`); add `data-focus-key` to the card-drawer openers and both settings openers and `tabindex="-1"` to `<main class="main-area">` in `+page.svelte`. Accept: cover the detached keyed opener with no matching replacement as well as the replacement-present and attached-opener cases, with mutation detection.
- [ ] 2.2 D2: `createApprovals.approve` returns false without publishing while `current.pending` is set, and on success focuses the element it is given (premise: `ui/src/lib/dashboard.ts:235-243`); the page passes the row's `<summary>`, captured before the await, and the button uses `aria-disabled`. Accept: Vitest asserts focus on success, none on failure or a stale generation, and no request while pending; mutations of each give `detection`.
- [ ] 2.3 D3: `flashNotice` clears `errorMsg` (premise: `+page.svelte:371`). Accept: `task ui:check`, `task ui:test` and `task verify` green; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge on the coordinator's message.
