# Proposal: usage-panel-744
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:5c0ca78dab6c

## Track

`design`: the change adds a spec Requirement (the board's usage panel) to the `harness` capability (protocol § 2 step 1). No gate file is touched; `design.md` holds the inventory and options.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Usage gets its own panel, loaded on its own** (recommended (a)). A "Subscription usage" panel sits under Model routing and asks for usage separately from the rest of the board, so Antigravity's two-second command never slows the board, and a usage failure never blanks the board. (b) Fold usage into the board's main load: one request, but every board load waits on Antigravity.
- **The panel refreshes itself once a minute while you look at it** (recommended (a)). It asks again every minute while the tab is visible, which is how often ateam re-reads the hosts anyway, and stops while the tab is hidden; each reading's age is redrawn at the same time. (b) Only when you reload the page: no timer, but the ages and figures go stale while the board stays open, which "near-live" rules out.
- **Each figure is shown the way its host gave it** (recommended (a)). Antigravity's figures read "62% left" and Codex's and Claude Code's read "38% used"; above 100% used is shown as given. (b) Turn everything into "left": one wording, but a number no host wrote, and use past the limit has no "left".
- **"unknown" replaces every missing piece, never 0, and a failed request shows nothing old** (option (b), judge ruling). A host with no reading shows "unknown" with the reason ateam gave; a window with no figure shows "unknown"; a window with no reset time shows "reset unknown". Whenever the usage request fails, all four hosts show "unknown" with the error, and the next request that succeeds shows its readings again; no earlier reading is kept. (a) Keep the last readings with their growing age after a failed refresh: avoids a blank minute, but adds a second failure state nothing requires.
- **Each host shows where its reading came from and how stable that source is** (recommended (a)). The source ("agy usage --json", Codex session logs, the Claude Code status line) and its stability ("documented", or "observed format" for Codex) are shown on every host, not only Codex. (b) Show only Codex's "observed format" label.
- **Browser tests use a stand-in Antigravity command and recorded Codex logs** (recommended (a), revised by the judge ruling). Every browser test starts ateam with a fake `agy` first on its command path and a throwaway home folder, since once the panel is on the board every test asks for usage; the usage test also gets one recorded Codex usage line. So the tests check the real server and panel end to end and never run your real `agy` or read your Codex history. (b) Fake only the browser's usage request: faster, but the server's half is never exercised in a browser.

## Why

#744 (milestone 29, #566 ruling): subscription usage needs a place on the board, near-live, with the age of each reading and "unknown" wherever no reading exists (HAAG R4). #742 added `/api/usage`; nothing shows it.

## What Changes

1. `ui/src/lib/usage.ts` (types, formatting, loader) and `ui/src/lib/UsagePanel.svelte`; `+page.svelte` renders the panel.
2. Vitest tests for the formatting and the render; a Playwright journey with a fake `agy` and a recorded Codex log.
3. `openspec/specs/harness/spec.md`: Requirement *Subscription usage panel on the board*.

## Scope & Non-Goals

- **In-bounds:** the files above, their tests, the e2e fixture, and this change.
- **Non-goals:** any server change (`/api/usage` is used as #742 shipped it); Claude Code's reader (#743); per-run tokens (#745); alerts or thresholds on old readings; the `/runs` mobile view.

## Definition of Done

- The panel shows, per host (Claude Code, Codex, Antigravity, Gemini CLI), each window's used or remaining share, its reset time and the reading's age; "unknown" wherever `/api/usage` has no reading, never 0; Codex marked "observed format".
- Vitest and Playwright tests citing the new Requirement, with mutation evidence per protocol § 3.
- `task verify`, `task ui:e2e` and `ateam doctor --check` green.
