# Proposal: repo-root-sync-621
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:d8047df1a9c2

## Track

`design`: D1 changes how every command finds the repository root (boot path) and D4 changes what happens to a corrupt state cache (durability). One capability (`harness`); no gate file touched by the plan. See `design.md`. Revised after the judge ruling of No at `sha256:f09f09ed2873`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The git repository is the root, wherever you run from** (D1). Running ateam in a subdirectory that has its own instruction file now uses the repository's one shared state, lease and handoffs instead of starting a separate set there; a folder with no git history still falls back to the nearest instruction file.
- **A separate set made earlier in such a subdirectory is shown, not lost** (D1-N, your choice: "#621: show nested .ateam read-only"). When you work in that subdirectory, pickup and session start name the old state folder and list the handoffs saved there, read-only, until you delete it; nothing is merged or deleted for you.
- **A mistyped forge name fails the sync** (D2). Naming any forge other than GitHub or Gitea now stops with an error and a failing exit code before anything is fetched or saved, instead of reporting success with nothing synced. Syncing without naming a forge is unchanged.
- **A handoff sent to the board does everything a command-line handoff does** (D3). The board's handoff endpoint stays, now releases your writer lease, posts the pull request comment and writes the commit statuses, takes the session from the request rather than from whoever started the board, and ignores fields only the server should set. A slot another session holds is still refused unless forced.
- **A corrupt state cache is saved, then stops blocking you** (D4). When the cache file cannot be parsed, ateam first saves an exact, verified copy beside it, says so in one line, and carries on from an empty state, keeping your writer and task leases. Cards, milestones and holds come back at the next sync; handoffs saved only in the cache do not come back, though any that were posted stay readable on their pull requests. If the copy cannot be saved, ateam stops with an error and changes nothing, as today.

## Why

#621, from the 2026-12-03 whole-repository review, all reproduced: a nested `AGENTS.md` gave `services/api/` its own `.ateam/`; `ateam state sync --forge typo` printed `"synced":0`, exited 0 and wrote a `typo` milestone entry; `POST /api/handoff` skips the handoff's side effects, stores client-sent `stale` and `auto_compacted`, and uses the serve process's session id; a corrupt `.ateam/state.json` failed every hook until deleted by hand. Four small defects ride along (design D5).

## What Changes

1. `cmd/ateam/main.go`: `findRepoRoot` per D1; `runStateSync` rejects an unknown `--forge` with exit 2; doctor prints `"violations": []`.
2. `internal/state`: nested-state notice for pickup and session-start (D1-N); `Load` preserves a corrupt cache and recovers (D4).
3. `internal/web/server.go`: `/api/handoff` reuses the CLI's handoff helpers (D3); unknown `/api/*` answers 404 JSON.
4. `internal/hook/hook.go`: no lease without a session id; session-start prints the D1-N notice.
5. `internal/mcpserver/server.go`: no response to a request without an `id`.
6. Tests for each; spec delta for the durable-state and board Requirements.

## Scope & Non-Goals

- **In-bounds:** the files above, their tests, this change's spec delta.
- **Non-goals:** sync with no forge configured (still exits 0); merging or deleting nested `.ateam/` directories; the board's other routes.

## Definition of Done

- A test per item with an independent expected value; `task mutate:check` `detection` on D1, D2, D3 and D4.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
