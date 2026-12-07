# Design: repo-root-sync-621

Drafted by the design skill in the developer run: claude, opus 5.5 (`claude-opus-5-5`), medium effort (ADR 0003's architect default is frontier/high; not routed by `.agents/review-policy.json`). Revised after the judge ruling of No at `sha256:f09f09ed2873` (PR #689 comment 7483574543): D2 approved as is, D1's algorithm approved, D3 and D4 rewritten to the ruling's replacement wording, D1's nested-state question added for the owner.

## Context

- `cmd/ateam/main.go:43` sets every command's root from `findRepoRoot(cwd)`; `main.go:828-843` stats `AGENTS.md` before `.git` at each level, so a nested `AGENTS.md` (for example `services/api/AGENTS.md`) wins over the repository's `.git` above it. A linked worktree's `.git` is a file; `os.Stat` matches it too.
- `main.go:469-496` (`runStateSync`): an unknown `--forge` falls to `cfg.Provider = p`; `SyncForgeBoard` returns `nil, nil` for it (`internal/state/forge.go:141-147`), and `MergeForgeCards` / `SetForgeMilestones` then write under that provider. `/api/sync` refuses an empty or `local` provider with 400 (`internal/web/server.go:939-943`).
- `POST /api/handoff` (`server.go:101`, `handleHandoff` `:594-648`) decodes the whole `state.Handoff` (`internal/state/state.go:471-486`), so a client can set `stale`, `stale_reason` and `auto_compacted`; it takes the session from `state.ResolveActiveSessionID` (`state.go:1422-1435`), which falls back to the serve process's environment and the writer lease; it saves through `SetHandoffGuarded` inside `state.Update`, so it releases no lease, posts no PR comment and writes no status. The CLI (`main.go:366-442`) and MCP (`internal/mcpserver/server.go:360-420`) do all three through `SaveHandoffReleasingLease` (`state.go:1491`), `PostPRHandoffComment` (`forge.go:992`) and `HandoffCommitStatuses` (`internal/state/commitstatus.go:746`). Tests: `internal/web/server_test.go:69-98` (save, 409, `?force=1`), `restored_ui_test.go:68`. The spec names the HTTP writer (`openspec/specs/harness/spec.md:313`, `:319`, `:460`).
- `state.go:1667-1684`: `Load` builds a missing cache from `defaultState()` plus the writer lease and task lease (`:1672-1677`), and returns `parse state cache` on bad JSON; `Update` (`:1776-1790`) and the hook (`internal/hook/hook.go:139-142`) fail on it, so every hook and state command fails until the file is deleted by hand. `Save` writes a temp file and renames it (`:1717-1745`). `state_test.go:278` (probe 3) asserts `Refresh` leaves corrupt bytes in place, per "preserve corrupt cache bytes on refresh failure" (`spec.md:287`).
- Pickup already reads another checkout's cache read-only for its handoff slots: `readWorktreeHandoffSlots` (`state.go:3659-3685`), printed as `    handoff:` lines (`:3546-3548`).
- Small: `server.go:114-123` serves `index.html` for any unmatched path, `/api/*` included, with 200; `hook.go:122-127` (`refreshWriterLease`, from `before-prompt` `:190` and `turn-end` `:313`) writes a lease with an empty session id while session-start (`:175`) requires one; `internal/mcpserver/server.go:130` skips only `notifications/*` without an `id`; `main.go:691,768` prints `"violations": null` when `CheckParity` returns nil.

## Goals / Non-Goals

- Goals: one state per repository from any subdirectory; an explicit unknown forge fails loudly; the HTTP handoff has the same effects as the CLI and MCP handoff; a corrupt cache is preserved and then stops blocking; the four small defects fixed.
- Non-goals: `ateam state sync` with no `--forge` in a repository with no forge (still exits 0); merging nested leases or handoff slots into the root state; the board's other routes.

## Decisions

**D1. Repository root (algorithm approved by the judge).** Walk up for `.git` (directory or file); if no ancestor has one, walk again for `AGENTS.md`; else the start directory.

**D1-N. A nested `.ateam/` the old walk created (walk boundary per the second judge ruling, PR #689 comment 7484273876; owner chose b: "#621: show nested .ateam read-only", relayed verbatim by the coordinator, 2026-12-07).** Who hits it: an adopter who ran ateam from under a nested `AGENTS.md`; that directory holds its own `state.json` (handoff slots, cards, mode) and possibly `writer.json`. After D1 nothing reads it.
(a) Leave it unread. Cost: none. Its handoff goals vanish from pickup silently; the files stay on disk, and handoffs that were posted remain as PR comments.
(b) Surface it read-only. Starting at the current working directory, pickup and session-start inspect it and each ancestor below the resolved repository root, excluding the root itself; for each `.ateam/state.json` found they print `Nested state (no longer read since #621): <dir>/.ateam` and one `    handoff: <goal> (<agent>@<branch>, <age>)` line per slot, decoded read-only as `readWorktreeHandoffSlots` decodes a cache but without its current-branch skip or slot filtering, so every nested slot is shown; an unreadable or malformed file prints the path alone. When the current directory is the root, no notice is shown. Nothing is written, merged or deleted; the notice stops when the user deletes the directory. Cost: about 30 lines plus a test; a few `stat` calls per pickup and session-start, within the hook budget. Forecloses nothing; a directory outside the current path is not found.
(c) Import its handoff slots into the root state once. Cost: slot conflicts with live root handoffs, the guarded-slot rules, lease ownership and a one-time-migration marker; the judge's ruling implies none of it.
Adopter seam: under (a) or (b) the adopter deletes the nested `.ateam/` by hand when done; under (b) they are told it exists.

**D2. An unknown `--forge` (approved by the judge).** Accept only `github` and `gitea` (trimmed, any case); otherwise a stderr line naming both and exit 2, before `Refresh`, any network call or state write.

**D3. `POST /api/handoff` (judge's replacement wording).** Keep the endpoint and its guarded-slot and `?force=1` behaviour. Decode only caller-owned fields: `goal` (required), `addresses`, `constraints`, `done_when`, `checks_to_run`, `agent`, `session_id`, and an optional `post` (default true, as MCP). Server-owned fields (`branch`, `checkpoint_sha`, `dirty`, `updated_at`, `stale`, `stale_reason`, `auto_compacted`) come from the server's refresh, never the body. The session is the request's `session_id` alone: no fallback to the serve process's environment or lease; an empty one saves with the existing no-session warning header. Save through `SaveHandoffReleasingLease`; then, unless `post` is false or the forge is local, `PostPRHandoffComment` and, when it posted and statuses are enabled, `HandoffCommitStatuses`, with the CLI's semantics: a held slot is 409 and saves nothing; a `LeaseReleaseError` is 500 naming the saved handoff and skips the post; an uncertain or failed post and a status error never fail the request and are reported in the response (`pr_comment`, `commit_statuses`, `writer_lease_kept`). Rejected alternative (delete it): needs an explicit owner scope decision, which the ruling did not find.
Adopter seam: a client that set server-owned fields sees them ignored; one that relied on `ateam serve`'s own session id must now send `session_id`.

**D4. A corrupt `.ateam/state.json` (judge's replacement wording).** Only a JSON parse failure triggers recovery; any other read error stays an error. First preserve the exact bytes at `.ateam/state.json.corrupt-<first 12 hex of their SHA-256>`: if that file exists, reuse it only when its bytes equal the corrupt bytes; otherwise write a temp file in `.ateam/`, sync and close it, and rename it onto that name (replacing an incomplete copy). If any step fails, return an error and leave `state.json` unchanged, as today. Once preserved, print one stderr line naming the copy and return the state a missing cache gets (`Load`'s not-exist branch, with the writer and task leases read independently). The next write replaces `state.json`. Repeat and concurrent loads of the same bytes reuse the verified copy; a racing writer's fresh `state.json` is never renamed or removed.
What recovery restores (stated in the spec scenario): leases (separate files) are kept; cards, milestones and holds come back at the next `ateam state sync` / refresh; mode resets to `on`; local handoff slots are not restored — a handoff that was posted is still readable as its PR comment, and pickup shows none until a new handoff.
Rejected alternatives: rename aside (can move a racing writer's fresh file); hook-only fallback (commands still fail).

**D5. Small defects (no ruling needed).** Unknown `/api/*` answers 404 JSON; `refreshWriterLease` writes nothing without a session id; the MCP loop answers no request without an `id`; doctor prints `"violations": []`.

## Risks / Trade-offs

- D3 keeps a second handoff entry point; it now reuses the same three helpers, so drift is limited to the request decoding.
- D4 replaces a hard stop with recovery that drops local handoff slots; the verified side copy keeps every byte, and preservation failure still stops.
- D5's MCP change drops a reply a misbehaving client might wait on; JSON-RPC 2.0 says notifications get none.

## Migration Plan

None. Nested `.ateam/` directories (D1-N) and `state.json.corrupt-*` copies are left for the user to delete.

## Open Questions

None. D1-N was ruled by the owner (option b); the remaining decisions await approval at the digest.
