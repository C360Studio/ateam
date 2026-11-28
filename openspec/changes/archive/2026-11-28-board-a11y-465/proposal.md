# Proposal: board-a11y-465
Approved-by: Coby Leuschke (2026-11-28) sha256:bece4aa8e7cd

## Track

`quick`: it changes the board's markup, styles and one dialog helper; it adds no spec Requirement and no spec delta, touches no capability text, adds no exported Go surface, and touches no gate file or boot path (`.agents/review-policy.json` sets no `design_paths`).

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The blue buttons get darker.** Primary buttons (Approve, New card) and the selected mode button change from `#3b82f6` to `#2563eb`, so white text on them passes WCAG AA (3.68:1 today, about 5.2:1 after). Nothing else changes colour.
- **Screen readers hear which tab and which Current Ops row is selected.** The three view tabs gain `aria-pressed`; Current Ops rows become plain buttons with `aria-pressed` instead of a `listbox` with no arrow keys (recommended). The other option is to keep the `listbox` and add arrow-key, Home and End handling, which is more code for a list nobody navigates as a list today.
- **Dirty and clean dots gain hidden text** ("uncommitted changes", "working tree clean") that screen readers read; sighted users see no change.
- **Closing a dialog by any means puts focus back on the button that opened it**, not only on Escape. The dialog remembers the focused element when it opens and focuses it again when it closes.
- **Status messages are announced when they appear** (recommended: one always-present polite status region in the page and one in each dialog, because a modal dialog hides everything outside it from screen readers, so a single page-level region would go silent while a dialog is open). The other option is the issue's single region, which misses messages shown inside dialogs.
- **No new test dependency** (recommended). The dialog helper moves to `ui/src/lib/` and gets a Vitest test with a stub dialog and document; the markup changes are checked in a real browser and recorded in the PR, since the existing tests render on the server and the page loads its data after mount. The other option adds `jsdom` (or `happy-dom`) and `@testing-library/svelte` to test the page in a simulated DOM.

## Why

#465, from the whole-repository review at `review/whole/2026-11-28-7629666` (accessibility is never cut). Premises in `tasks.md`; the focus-return and live-region findings are traced, not run in a browser. The harness scenario *Repository and dashboard behavior* says "Dialogs SHALL contain focus, support Escape, and expose submission feedback" and has no test.

## What Changes

1. `.btn.primary` and `.mode-btn.active` use `#2563eb`.
2. Tabs carry `aria-pressed`; Current Ops rows drop `role="listbox"`/`option` for `aria-pressed` buttons.
3. Each dot carries visually hidden text through a new `.sr-only` class.
4. `openModal` moves to `ui/src/lib/modal.ts`, saves `document.activeElement` at open and refocuses it on destroy.
5. Every `role="status"` element stays rendered while its container is; only its text changes.

## Scope & Non-Goals

- **In-bounds:** `ui/src/routes/+page.svelte`, new `ui/src/lib/modal.ts` and `modal.test.ts`.
- **Non-goals:** a full WCAG audit of the board; `role="alert"` banners (announced on insertion); other colours; a spec delta (the existing Dialogs sentence already covers the dialog behaviour, and the rest is never-cut accessibility, not a contract change).

## Definition of Done

- Vitest: opening a dialog calls `showModal` (native focus containment and Escape); destroying it refocuses the saved opener and closes a dialog that is open; each shown able to fail by mutation (`cp` + SHA-256).
- Browser check recorded in the PR: tab and row `aria-pressed`, dot text, status regions present before text, focus back on the opener after Close and after Escape.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
