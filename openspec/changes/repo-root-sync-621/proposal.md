# Proposal: repo-root-sync-621
Approved-by:

## Track

`design`: D1 changes how every command finds the repository root (boot path) and D4 changes what happens to a corrupt state cache (durability). One capability (`harness`); no gate file touched by the plan. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The git repository is the root, wherever you run from** (D1). Running ateam in a subdirectory that has its own instruction file now uses the repository's one shared state, lease and handoffs instead of starting a separate set there; a folder with no git history still falls back to the nearest instruction file. A separate set made earlier is left on disk, unread. The other option drops that fallback.
- **A mistyped forge name fails the sync** (D2). Naming any forge other than GitHub or Gitea now stops with an error and a failing exit code before anything is fetched or saved, instead of reporting success with nothing synced. Syncing without naming a forge is unchanged. The other option only warns.
- **The board no longer accepts handoffs over HTTP** (D3). Its handoff endpoint, which nothing calls and which skipped the lease release, the pull request comment and the status a real handoff makes, is removed; handoffs go through the command line or the MCP tool. The other option rebuilds it to match.
- **A corrupt state cache no longer blocks you** (D4). When the cache file cannot be read, ateam saves a copy of it beside the original, says so in one line, and carries on from an empty state, so hooks and commands keep working; the cached board, holds and handoffs come back at the next sync and handoff. The other option keeps commands failing and only stops hooks failing.

## Why

#621, from the 2026-12-03 whole-repository review, all reproduced: a nested `AGENTS.md` gave `services/api/` its own `.ateam/`; `ateam state sync --forge typo` printed `"synced":0`, exited 0 and wrote a `typo` milestone entry; `POST /api/handoff` has no caller and skips the handoff's side effects; a corrupt `.ateam/state.json` failed every hook until deleted by hand. Four small defects ride along (design D5).

## What Changes

1. `cmd/ateam/main.go`: `findRepoRoot` per D1; `runStateSync` rejects an unknown `--forge` with exit 2; doctor prints `"violations": []`.
2. `internal/web/server.go`: remove `/api/handoff`; unknown `/api/*` answers 404 JSON.
3. `internal/state/state.go`: `Load` keeps a side copy of a corrupt cache and returns the default state (D4).
4. `internal/hook/hook.go`: `refreshWriterLease` writes nothing without a session id.
5. `internal/mcpserver/server.go`: no response to a request without an `id`.
6. Tests for each; spec delta for the handoff, durable state and board Requirements.

## Scope & Non-Goals

- **In-bounds:** the files above, their tests, this change's spec delta.
- **Non-goals:** sync with no forge configured (still exits 0); moving or deleting old nested `.ateam/` directories; the board's other routes.

## Definition of Done

- A test per item with an independent expected value; `task mutate:check` `detection` on D1, D2 and D3 (the issue's first three), and on D4.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
