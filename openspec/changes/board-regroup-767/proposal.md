# Proposal: board-regroup-767
Approved-by:
Judged-by: codex (gpt-6.2-astra, medium) sha256:e9adfc22d694

## Track

`design`: the change adds a spec Requirement (the board's status bar and four tabs) to the `harness` capability and changes where an existing one places the Gates panel (protocol § 2 step 1). No gate file is touched; `design.md` holds the inventory and options.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **One pull request, not a split** (recommended (a)). The status bar, the four tabs, the session drawer and the narrow layout land together, one step per commit, because they all rewrite the same part of one page and the same browser journeys. (b) Two pull requests: the tabs first, the drawer and narrow layout second, rewriting the same lines twice.
- **The tabs behave like standard tabs** (recommended (a)). Arrow keys, Home and End move between them, only the selected tab is a Tab stop, and a screen reader announces them as tabs. Choosing a count in the status bar opens its tab and puts focus on that tab. (b) Keep today's toggle buttons, each its own Tab stop.
- **The board always opens on Needs you** (recommended (a)). Reloading the page returns to Needs you. (b) Remember the tab in the address, so a reload or a pasted link keeps it.
- **Session context opens in the existing side drawer** (recommended (a), judge wording). The drawer opens one session at a time. Details on a Running now row opens that session, and the worktree link in a card's details opens that same session in the drawer instead of jumping to a list that is now on another tab. The drawer shows what Selected Session Context shows today, including the agent-written fence and tokens, and closing it returns focus to the control that opened it when it is still there. (b) Expand the row in place.
- **The status bar counts every card, whatever the Work filters say** (recommended (a)). "Need you" counts the gates listed under Needs you; in progress, in review and blocked count the cards in those columns. The sync age reads like the other ages on the board ("3m ago"), or "not synced" when the board has never synced. (b) Counts follow the Work filters, so they change while you type in the filter box.
- **Done is collapsed in both Board and Table** (recommended (a)). One "Show done (N)" control, off by default, adds the Done column and the done rows back. (b) Collapse Done on the board only; the table keeps every row.
- **Harness shows tokens for every worktree, collapsed** (recommended (a), judge wording). A "Tokens by worktree" section, closed by default, lists each worktree's counts, labelled by worktree, once opened; the session drawer still shows the one worktree's counts. The board already gets every worktree's counts in one answer, so the section asks once a minute while open, as the drawer does. (b) Tokens only in the session drawer, and Harness says where to find them.
- **The spec keeps its existing names** (recommended (a)). The new requirement says "Running now" is the Current Ops list and "Specs" is the OpenSpec tab, so only the Gates requirement's position changes. (b) Rename them in every requirement that uses them.

## Why

#767 (v0.6.2 Board UX), from the owner's 2026-12-09 UI review: the page is 17,302px tall at 1600px, opens on reference data, and "Waiting on you" starts 1,059px down. Owner decision on the issue: friction under the feature freeze (#705).

## What Changes

1. `ui/src/routes/+page.svelte`: status bar in place of the title; four tabs (Needs you, Work, Specs, Harness); existing panels moved into them; Running now rows with a Details button opening the drawer; Done collapsed; narrow layout.
2. `ui/src/lib/board.ts`: a status counts helper, with Vitest tests; the sync age reuses `relativeAge`.
3. `ui/src/lib/RunTokens.svelte`: takes a list of worktree paths and labels each, so one panel serves Harness and the drawer.
4. `ui/e2e/board.spec.ts`: the five journeys follow the new layout; new journeys for the tabs from the keyboard, the status counts and the session drawer.
5. `openspec/specs/harness/spec.md`: new Requirement *Board status bar and tabs*; *Read-only owner gates and judge rulings on the board* places the panel on Needs you.

## Scope & Non-Goals

- **In-bounds:** the files above, their tests and this change.
- **Non-goals:** grouping Work by milestone; any new API route, payload field or data; restyling panels beyond moving them; the `/runs` view.

## Definition of Done

- Each DoD bullet of #767 holds; every fact shown today is reachable from a tab, the status bar or the drawer.
- Vitest for the count helper, the sync-age text and a multi-path `RunTokens` with literal expectations; Playwright journeys for keyboard tabs with focus kept, a status count opening its tab, a proposal under Needs you without opening Specs, the drawer from Running now and from a card's worktree link; each cites the new Requirement; mutation outcomes in the PR.
- `task verify`, `task ui:e2e` and `ateam doctor --check` green.
