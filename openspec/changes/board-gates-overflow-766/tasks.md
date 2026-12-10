# Tasks: board-gates-overflow-766

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1: give `GatesPanel.svelte`'s section the Usage panel's card declarations and margin, `a { color: #93c5fd }`, `.warn { color: #fde68a }`, and drop the `strip` class (premise: `ui/src/lib/GatesPanel.svelte:14,71-100`; `.strip` is scoped to `+page.svelte`). Accept: the journey's card and contrast assertions.
- [ ] 2.2 D2 and D3: `.strip` columns `minmax(0, 1fr) minmax(0, 1.25fr)`, one `minmax(0, 1fr)` column under `@media (max-width: 1100px)`, `.ops-row { flex-wrap: wrap }`, `.ops-row-main { flex: 1 1 auto }`, `.ops-row-meta` shrinkable and wrapping with `overflow-wrap: anywhere` on its branch (premise: `+page.svelte:1790-1870`). Accept: the journey's width assertions; screenshots at 760, 960 and 1280px show no overlapping row text.
- [ ] 2.3 The journey in `ui/e2e/board.spec.ts` for 760px and 960px, run against this branch and against a 96343b6 build (`ATEAM_E2E_BINARY`), with both outcomes recorded here. Generated checks are not used: the inputs are two fixed widths the issue names and one long-titled row, with no interacting grammar, law or history.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge on the coordinator's message.
