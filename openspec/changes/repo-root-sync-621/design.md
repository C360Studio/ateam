# Design: repo-root-sync-621

Drafted by the design skill in the developer run: claude, opus 5.5 (`claude-opus-5-5`), medium effort (ADR 0003's architect default is frontier/high; not routed by `.agents/review-policy.json`).

## Context

- `cmd/ateam/main.go:43` sets every command's root from `findRepoRoot(cwd)`; `main.go:828-843` stats `AGENTS.md` before `.git` at each level, so a nested `AGENTS.md` (for example `services/api/AGENTS.md`) wins over the repository's `.git` above it. A linked worktree's `.git` is a file; `os.Stat` matches it too.
- `main.go:469-496` (`runStateSync`): an unknown `--forge` value falls to `cfg.Provider = p`; `SyncForgeBoard` returns `nil, nil` for it (`internal/state/forge.go:141-147`), and `MergeForgeCards` / `SetForgeMilestones` then write under that provider. The board's `/api/sync` refuses an empty or `local` provider with 400 (`internal/web/server.go:939-943`).
- `internal/web/server.go:101` routes `POST /api/handoff` to `handleHandoff` (`:594-648`). Its only references are `internal/web/server_test.go:69-98` and `restored_ui_test.go:68`; `ui/src` has none. It saves the handoff but releases no lease, posts no PR comment and writes no status, unlike `ateam state handoff`. The spec names "the HTTP API" as a handoff writer (`openspec/specs/harness/spec.md:313`, `:319`) and the board Requirement lists handoff updates (`:460`).
- `internal/state/state.go:1681-1684`: `Load` returns `parse state cache` on bad JSON; `Update` (`:1776-1790`) and the hook (`internal/hook/hook.go:139-142`) fail on it, so every hook and state command fails until the file is deleted by hand. `state_test.go:278` asserts that `Refresh` leaves the corrupt bytes in place, per the Requirement sentence "preserve corrupt cache bytes on refresh failure" (`spec.md:287`).
- Small: `server.go:114-123` serves `index.html` for any unmatched path, `/api/*` included, with 200; `hook.go:122-127` (`refreshWriterLease`, called from `before-prompt` `:190` and `turn-end` `:313`) writes a lease with an empty session id while session-start (`:175`) requires one; `internal/mcpserver/server.go:130` skips only `notifications/*` without an `id`, answering any other id-less request; `main.go:691,768` prints `"violations": null` when `CheckParity` returns a nil slice.

## Goals / Non-Goals

- Goals: one state per repository from any subdirectory; an explicit unknown forge fails loudly; no handoff writer that skips the handoff's side effects; a corrupt cache never blocks the user; the four small defects fixed.
- Non-goals: `ateam state sync` with no `--forge` in a repository with no forge (still exits 0 with nothing synced, as skills call it everywhere); migrating or deleting a nested `.ateam/` the old walk created; the board's other routes.

## Decisions

**D1. Which directory is the repository root (recommended: a).**
(a) Walk up looking for `.git` only; if no ancestor has one, walk again for `AGENTS.md`; else the start directory. Cost: one extra loop. Keeps a git-less checkout with `AGENTS.md` working.
(b) `.git` only, else the start directory. Cost: smaller; a git-less unpacked tree now gets state in whatever directory the command ran from.
Adopter seam: a monorepo with nested `AGENTS.md` files now shares one `.ateam/` at the git root. A nested `.ateam/` the old walk created is left in place, unread; doing nothing means each subdirectory keeps its own lease and handoffs.

**D2. An unknown `--forge` on `ateam state sync` (recommended: a).**
(a) Accept only `github` and `gitea` (trimmed, any case); otherwise print the allowed values to stderr and exit 2 before any network call or state write. Cost: a few lines. Matches the board's refusal.
(b) Keep accepting it and print a warning. Cost: none; still writes `forge_milestones["typo"]` and exits 0, so a script cannot tell.
Adopter seam: a script passing `--forge local` or a typo now fails; one passing no `--forge` is unchanged.

**D3. `POST /api/handoff` (recommended: a).**
(a) Delete the route, handler and its tests, and drop "the HTTP API" / `?force=1` / HTTP 409 from the handoff scenarios and "handoff" from the board Requirement. Cost: about 55 lines removed. The CLI and MCP handoff stay the only writers, both with lease, comment and status side effects.
(b) Make it match the CLI: release the lease, post the PR comment, write statuses, take the session from the request. Cost: a second copy of the handoff path with no caller to need it.
Adopter seam: a client posting to it gets the board's 404 (D5 small item); none is known (`git log -S handleHandoff` shows only `9df48be`, the first commit, and `ui/src` has no caller).

**D4. A corrupt `.ateam/state.json` (recommended: a).**
(a) On a parse failure, `Load` copies the bytes to `.ateam/state.json.corrupt-<12 hex of their sha256>` (written once; an existing copy is kept), prints one stderr line naming it, and returns the default state; the next write replaces the file. Bytes are kept even when two processes race, since the copy is content-named and nothing is renamed. Cost: one helper in `state`. Changes "preserve corrupt cache bytes on refresh failure" to "preserve them in a side copy".
(b) Only the hook swallows the error (stderr line, empty output); state commands keep failing and name the file to delete. Cost: smaller; the user still deletes by hand, so the reported defect stays for every command but hooks.
(c) Rename the file aside. Cost: a process holding stale bytes can rename the fresh file another process just wrote, losing it.
Adopter seam: cached handoffs, cards and holds in the corrupt file are gone from pickup until the next sync and handoff; handoffs also survive as PR comments. Doing nothing keeps every hook failing.

**D5. Small defects (recommended: fix all as listed; no ruling needed).**
Unknown `/api/*` path answers 404 JSON; `refreshWriterLease` writes nothing without a session id, as session-start does; the MCP server answers no request without an `id` (JSON-RPC notifications get no response); doctor prints `"violations": []`.

## Risks / Trade-offs

- D1 moves state for anyone who ran ateam from under a nested `AGENTS.md`; their nested lease and handoffs stop showing. Low: the old behaviour was the defect.
- D4 trades a hard stop for silent-ish data loss of a runtime cache; the side copy and stderr line keep it recoverable.
- D5's MCP change drops a reply a misbehaving client might wait on; JSON-RPC 2.0 says notifications get none.

## Migration Plan

None. Old nested `.ateam/` directories and `state.json.corrupt-*` copies are left for the user to delete.

## Open Questions

None needing an owner ruling beyond D1-D4's recommended options.
