# Proposal: board-focus-622
Approved-by:

## Track

`quick`: it adds no Requirement (its tests cite the existing `harness` Requirement *Board state and authenticated API access*, whose scenario already says dialogs contain focus, so the change carries no spec delta and sets `skip_specs`), touches one capability, adds no exported surface reachable from an adopting repository, and touches no gate file, boot path or durability path (`ui/src/lib/` and `ui/src/routes/+page.svelte` only).

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. A closed dialog whose opener is gone returns focus to that opener's replacement** (recommended (a)). Today a keyboard user who moves a card's column from its drawer, or switches repository from settings, lands on the page body when the dialog closes, because the button that opened it was re-rendered. After (a), the buttons that open the card drawer carry `data-focus-key="card:<id>"` and the two settings buttons (`+ Repo`, the user button) carry `data-focus-key="settings"`; when the opener is detached, the dialog focuses the first connected element with the same key, so focus lands on the card in its new column or on a settings button. Option (b): focus the board's `<main>` instead, which needs no attributes but drops the user away from the card they were working on.
- **D2. Approve keeps focus while it runs and hands it to the change's row when it succeeds** (recommended). Today the Approve button is `disabled` while pending (which drops its focus) and unmounts on success. After this, it is `aria-disabled` while pending (a click then does nothing), and on success focus moves to the row's `<summary>`, which stays on screen.
- **D3. Any later success notice clears the error banner** (recommended (a)). Today the `role="alert"` banner stays up after a later action succeeds, until a dashboard reload. After (a), showing a success notice clears it. Option (b): clear it only on a success of the same action, which needs each action to remember its own error.

## Why

#622, from the whole-repository review at `review/whole/2026-12-03-17fb68e` (class: accessibility, never cut). `openModal` (`ui/src/lib/modal.ts`) refocuses its opener with no `isConnected` check, which left #465's fix incomplete; `modal.test.ts` covers only an attached opener.

## What Changes

1. `ui/src/lib/modal.ts`: refocus the opener when connected, else the first connected element with its `data-focus-key`.
2. `ui/src/lib/dashboard.ts` `createApprovals.approve`: refuse while one is pending, and focus a passed element on success.
3. `ui/src/routes/+page.svelte`: the `data-focus-key` attributes, `aria-disabled` and the summary passed to Approve, and `flashNotice` clearing `errorMsg`.

## Scope & Non-Goals

- **In-bounds:** the files above, their Vitest files and this change.
- **Non-goals:** other dialogs' openers (the New Card button and requirement cards stay mounted), a component-test harness (jsdom or Testing Library), and browser runs.

## Definition of Done

- Vitest cases for a detached opener (with and without a key) and for the Approve focus move and pending refusal; a mutation of each gives `detection`.
- `task ui:check`, `task ui:test` and `task verify` green; change archived per the Close rule.
