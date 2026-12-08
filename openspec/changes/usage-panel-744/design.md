# Design: usage-panel-744

## Context

Opened in this run at `d622b03`:

- `internal/web/server.go:111` registers `GET /api/usage`; `:817-824` `handleUsage` sets `Cache-Control: no-store`, applies `validateReadRequest` (loopback-or-token) and writes `usage.Reader.Read`.
- `internal/usage/usage.go:19` `cacheTTL` 60 s: a request inside a minute reuses the last reading, so polling faster than 60 s shows nothing newer. `:22-29` `Window{group?, window?, window_minutes?, remaining_fraction?, used_percent?, resets_at?}`, pointer fields so a real 0 differs from absence. `:32-41` `Host{host, status: ok|unknown, reason?, source, stability?, read_at?, plan_type?, windows?}`. `:44-46` `Report{hosts}`, fixed order claude, codex, antigravity, gemini (`:81-88`).
- `internal/usage/antigravity.go:13-14` source `agy usage --json`, stability `documented`; `:86` a window carries `group`, `window` (`weekly`, `5h`) and `remaining_fraction` 0–1. `internal/usage/codex.go:19-20` source `Codex rollout token_count events`, stability `observed format`; Codex windows carry `used_percent` (may exceed 100) and `window_minutes`, no `window` name.
- #743 (PR #753, open, design): `claude` becomes `ok` with windows named by Claude Code (`five_hour`, `seven_day`, `spend_limit`) carrying `used_percent` and `resets_at`, stability `documented`. Same shape; the panel needs no change when it lands.
- `internal/web/server.go:352-353` `handleState` holds `s.mu` for the whole state build.
- `ui/src/routes/+page.svelte:458` renders `ModelRoutingPanel` above Current Ops (`:459`); `:382` the page's only `onMount`. The board has no poll: `loadDashboard` (`:167-180`) runs on load and after actions.
- `ui/src/lib/dashboard.ts:136-165` `createDashboardLoader`: fetch with auth headers, `responseError` on non-2xx, generation counter drops stale replies. `ui/src/lib/board.ts:859-867` `relativeAge(ts, now)` returns `Ns/m/h/d ago`, clamps future times to `0s ago` and returns `unknown age` for a missing or bad time.
- `ui/src/lib/ModelRoutingPanel.svelte:15-46` panel pattern (section, heading, status, `dl`); `ui/src/lib/SessionFacts.test.ts:1-3` renders components with `svelte/server` `render` in Vitest.
- `ui/e2e/fixtures.ts:16-26` `serverEnv` passes only `PATH` and a temp `HOME` to `bin/ateam serve`, so Codex reads an empty temp home today and a developer's real `agy` on `PATH` would run, call Google and make the journey depend on that machine.
- `git log -S 'api/usage' -- ui` returns nothing: no UI reads usage yet.

## Goals / Non-Goals

**Goals:** a read-only panel showing each host's windows as `/api/usage` gives them, with reset time and reading age, refreshed near-live; "unknown" for every missing piece, never 0 (HAAG R4).

**Non-goals:** server or reader changes, Claude Code acquisition (#743), per-run tokens (#745), thresholds or alerts on old readings, `/runs`.

## Decisions

**D1. Separate panel, separate request.** (a) *Recommended:* `UsagePanel.svelte` under `ModelRoutingPanel` (`+page.svelte:458`), fed by its own `/api/usage` loader in `ui/src/lib/usage.ts` built like `createDashboardLoader` (generation counter, `responseError`). Cost ~40 lines of TS. A first `agy` run (~2 s) never delays `/api/state`, and a usage failure never sets the board's `errorMsg`. (b) Add `usage` to `/api/state`: one request, but `handleState` holds `s.mu` for the whole build and would wait on `agy`; forecloses nothing else. *Adopter seam:* none; the panel appears with `ateam serve`, no config.

**D2. Refresh.** (a) *Recommended:* load on mount and every 60 s (matching `cacheTTL`) while `document.visibilityState === 'visible'`, loading at once when the tab becomes visible again; the same tick updates the `now` used for ages. Interval and listener removed on destroy. Cost ~15 lines. (b) Load once per page load: ages freeze, contrary to "near-live". (c) A faster poll (e.g. 10 s): no newer data inside the server's 60 s cache, only fresher age text. *Adopter seam:* an idle hidden tab makes no requests.

**D3. Figures as the host gave them.** (a) *Recommended:* `remaining_fraction` renders `N% left` (fraction × 100, rounded to a whole percent, exact value in `title`); `used_percent` renders `N% used`, unclamped, so `120% used` stays. Window label: `window` when present (Antigravity `weekly`, Claude `five_hour`), else `window_minutes` as `5h` / `7d` / `N min`; Antigravity windows prefixed by `group`. Codex `plan_type` shown when present. (b) Normalise to "left": one wording, but invents a figure, and over-limit use has none — the case #742 D3 rejected. *Adopter seam:* a new host using either field renders without a panel change.

**D4. Unknown everywhere a reading is missing.** (a) *Recommended:* a host with `status !== 'ok'` shows `unknown` and its `reason`; an ok host with no `read_at` shows `unknown age`; a window with neither figure shows `unknown`; no `resets_at` shows `reset unknown`; an ok host with no windows shows `unknown`. A failed first load (non-2xx, network, bad JSON, or a response without a `hosts` array) lists the four known hosts as `unknown` with the error. A failed refresh keeps the last readings, their ages still growing from `read_at`, under a `role="status"` line "Refresh failed: <error>". No code path formats a missing value as a number. Cost ~10 lines over (b). (b) Replace readings with unknown on any failed refresh: simpler, but a single dropped request blanks a true reading for a minute. *Adopter seam:* an older server without `/api/usage` (404) shows four unknowns with the error, not a broken board.

**D5. Source and stability on every host.** (a) *Recommended:* each host row shows `source` and, when present, `stability` (`documented`, `observed format`), so Codex's label sits in the same place as everyone else's. (b) Special-case Codex: a hard-coded host name in the UI that #743 or a new host would have to extend. *Adopter seam:* a reader that changes its stability string changes the label with no UI edit.

**D6. Browser journey fixture.** (a) *Recommended:* the Playwright journey starts `bin/ateam serve` with `PATH` prefixed by a fixture directory holding a shell `agy` that prints a recorded `agy usage --json` answer, and `CODEX_HOME` at a fixture holding one recorded `token_count` line (the shape `internal/usage/testdata/codex-token-count.jsonl` already records). It asserts four hosts, Antigravity's `% left` with reset and age, Codex's `% used` with `observed format`, Claude Code and Gemini CLI `unknown` with reasons, and no `0%` on an unknown host. Cost: two fixture files, ~25 lines; POSIX `sh` only, as the existing e2e already assumes git. (b) `page.route` stub of `/api/usage`: no fixture, but the server half is never driven by a browser. *Adopter seam:* none; test-only.

Rendering detail and formatting live in pure functions in `usage.ts` (window label, figure, reset, host rows from a report or an error) so Vitest checks them without a browser; `UsagePanel.svelte` only lays them out.

## Risks / Trade-offs

- Ages use the browser clock against server-written `read_at`; skew shifts the age, and a future time clamps to `0s ago` (`relativeAge`), never a negative age.
- Rounding a fraction to a whole percent can show `100% left` for 0.996; the exact value stays in `title`.
- The fixture `agy` is `sh`; the e2e suite does not run on Windows today.

## Migration Plan

Single PR, UI only. Nothing to migrate.

## Testing

Examples suffice: there is no grammar, stated law or order-dependent history beyond D4's first-load versus refresh-failure, which two examples cover. Vitest (independent literals): fraction 0.62 → `62% left`; used 38 → `38% used`; used 120 → `120% used`; used 0 → `0% used` (a real 0 stays 0); a window with neither → `unknown`; `window_minutes` 300 → `5h`, 10080 → `7d`; no `resets_at` → `reset unknown`; unknown host → `unknown` with reason and no `%` in its row; ok host without `read_at` → `unknown age`; first-load failure → four unknown hosts with the error; refresh failure after success → readings kept plus the failure line; Codex row shows `observed format`. Render test over `UsagePanel` with a fixture report asserts the four host names in order. Playwright per D6. Mutation (protocol § 3, `cp` + SHA-256): render a missing figure as `0%`; drop the kept readings on refresh failure; drop the stability label.

## Open Questions

None beyond D1–D6; each is answered by its recommended option unless the owner names another.
