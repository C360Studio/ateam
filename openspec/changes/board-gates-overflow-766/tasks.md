# Tasks: board-gates-overflow-766

## 1. Approval

- [x] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 D1: give `GatesPanel.svelte`'s section the Usage panel's card declarations and margin, `a { color: #93c5fd }`, `.warn { color: #fde68a }`, and drop the `strip` class (premise: `ui/src/lib/GatesPanel.svelte:14,71-100`; `.strip` is scoped to `+page.svelte`). Accept: the journey's card and contrast assertions.
- [x] 2.2 D2 and D3: `.strip` columns `minmax(0, 1fr) minmax(0, 1.25fr)`, one `minmax(0, 1fr)` column under `@media (max-width: 1100px)`, `.ops-row { flex-wrap: wrap }`, `.ops-row-main { flex: 1 1 auto }`, `.ops-row-meta` shrinkable and wrapping with `overflow-wrap: anywhere` on its branch (premise: `+page.svelte:1790-1870`). Accept: the journey's width assertions; screenshots at 760, 960 and 1280px show no overlapping row text (round 2: the overlap check is the journey's geometry assertion at 760, 960 and 1280px, task 4.2; the round-1 evidence had screenshots at 760 and 1280px only).
- [x] 2.3 The journey in `ui/e2e/board.spec.ts` for 760px and 960px, run against this branch and against a 96343b6 build (`ATEAM_E2E_BINARY`), with both outcomes recorded here. Generated checks are not used: the inputs are two fixed widths the issue names and one long-titled row, with no interacting grammar, law or history.

### Evidence

- Journey `at <760|960>px the Gates panel is a card with readable links and the page does not scroll sideways` (`ui/e2e/board.spec.ts`): passes on this branch (`task ui:e2e`, 9 passed). Against a build of 96343b6 (`git archive 96343b6`, `vite build`, `go build`, run with `ATEAM_E2E_BINARY`), both widths fail: `Expected: "rgb(17, 24, 39)" Received: "rgba(0, 0, 0, 0)"` (the panel's background).
- Mutation (non-destructive: `cp` backup, SHA-256 matched after each restore; each mutant rebuilt with `task build`): M2 drop `.gates a` colour, `detection` (contrast `1.89`, expected `>= 4.5`); M3 drop the card background, `detection`; M4 `+page.svelte` as on `main` (bare `fr` tracks, no row wrap), `detection` (`scrollWidth` 1200 at 760px, 1203 at 960px); M1 bare `fr` tracks with row wrap kept, `survivor`: wrapping rows alone keep the document within the viewport, on the fixture and on this repository's live state at 760, 960, 1280 and 1600px. `minmax(0, …)` stays as approved in D2, a second guard on the session-context card's content.
- Live state, final build: document width equals the viewport at 760, 960, 1280 and 1600px; screenshots at 760 and 1280px show wrapped ops rows with no overlapping text and the Gates card with `#93c5fd` links.
- Not covered by a test: D3's 1100px stack and the row wrap's no-overlap layout (checked by screenshot only).

## 4. Review round 1 (REQUEST CHANGES at 31c1f6b)

- [x] 4.1 An identifier with no break opportunity (a branch `claude/` + 160 `x`, which `git check-ref-format --branch` accepts) in the Current Ops header or a selected claim's context fields widened the document: `.strip` sets the inherited `overflow-wrap: anywhere`, so every text in both cards may wrap, while the ops-row title keeps its `nowrap` truncation. The journey puts that branch in the header and on a claim, asserts document width before and after selecting the claim, and runs at 760, 960 and 1280px.
- [x] 4.2 The journey's assertions are soft, so a build of 96343b6 reports every one, and an ops-row geometry assertion (no two visible parts of a row overlap) replaces the screenshot check.

### Evidence, round 2

- Build of 96343b6, all three widths fail every soft assertion: Gates background `rgba(0, 0, 0, 0)`; card differs from the Usage panel; link contrast `1.89`; document width with the header branch 2325 (760px), 2327 (960px), 2327 (1280px); document width with the claim selected 3460 at each.
- This branch: `task ui:e2e` passes (10 journeys).
- Mutation (`cp` backup, SHA-256 matched after each restore, each rebuilt with `task build`): M5 no `overflow-wrap` on `.strip`, `detection` (header and selected widths 1446); M7 `overflow-wrap: normal` on `.context-grid` only, `detection` by the selected-claim width alone (1386; 1943 at 1280px); M8 `overflow-wrap: normal` on `.status-chip` only, `detection` by the header width (1406); M9 ops-row flex rules as on `main`, `detection` by the overlap assertion at all three widths (`row 1: claude / claude/xxx…`); M6 `.ops-row` without `flex-wrap` alone, `survivor`: the shrinking, wrapping meta block already keeps the parts apart, so the row's own wrap is a second guard.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge on the coordinator's message.
