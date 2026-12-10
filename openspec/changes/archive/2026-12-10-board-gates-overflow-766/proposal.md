# Proposal: board-gates-overflow-766
Approved-by: cglusky (2026-12-10) sha256:36beed237542

## Track

`quick`: it adds no Requirement (its journey cites the existing `harness` Requirement *Board state and authenticated API access*, so the change carries no spec delta and sets `skip_specs`), touches one capability, adds no exported surface reachable from an adopting repository, and touches no gate file, boot path or durability path (`ui/src/lib/GatesPanel.svelte`, `ui/src/routes/+page.svelte` and `ui/e2e/` only).

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. The Gates panel gets the Usage and Model routing panels' card** (recommended). Today its styles are the page's scoped `.strip`, which Svelte never applies inside a child component, so it has no background, padding or border and its links are the browser's `#0000ee`. After: the same card (`#111827`, `#334155` border, 12px radius, 1rem padding, 1.4rem side margin), links in the theme's `#93c5fd` (9.8:1 on the card), and its warning text in the page's `#fde68a` instead of `#b45309` (3.5:1, below AA).
- **D2. Current Ops' two cards may shrink below their content, and its rows wrap instead of overlapping** (recommended). Measured on this repository at 760px and 960px: the document is 1,246px wide because `.strip` is `grid-template-columns: 1fr 1.25fr`, whose `1fr` cannot shrink below the min-content of the longest unwrapped ops-row (969px). After: `minmax(0, 1fr) minmax(0, 1.25fr)`; an ops row wraps its branch and badges onto a second line when the title does not fit, rather than painting the badges over the title (which `minmax` alone causes at 1280px). The board columns already scroll inside their own container and are unchanged.
- **D3. Below 1100px Current Ops stacks its two cards** (recommended (a)). At 760px the side-by-side cards would be about 330px each, wrapping every ops row and the session facts into narrow columns. (a) one column below 1100px; (b) keep two columns at every width.

## Why

#766, from the owner's 2026-12-09 UI review at build 96343b6: the Gates panel is the one the owner most needs to read, and the board is meant to sit beside herdr or Enjoy, so a narrow window is the normal case.

## What Changes

1. `ui/src/lib/GatesPanel.svelte`: its own card and link styles (D1); drop the inert `strip` class.
2. `ui/src/routes/+page.svelte`: `.strip` columns, the 1100px media query, and `.ops-row` wrapping (D2, D3).
3. `ui/e2e/board.spec.ts`: one journey per width (760px, 960px) that serves a state with a long-titled claim and a `status:needs-decision` issue, and asserts the panel's card styles match the Usage panel's, its link contrast is at least 4.5:1, the document is no wider than the viewport, and the board columns scroll inside their own container.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** other panels' colours, a shared theme stylesheet or CSS variables, the board columns' own layout, and widths below 760px.

## Definition of Done

- The journey passes on this branch and fails on a build of 96343b6 (both assertions: card/contrast and document width), recorded in `tasks.md`.
- `task ui:check`, `task ui:test`, `task ui:e2e` and `task verify` green; change archived per the Close rule.
