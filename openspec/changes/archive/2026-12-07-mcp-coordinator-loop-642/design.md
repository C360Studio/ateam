# Design: mcp-coordinator-loop-642

Drafted by claude (opus, medium) following `.agents/skills/design/SKILL.md`; the architect contract's default is `high` effort, and this draft ran at the developer run's `medium`.

## Context

Opened in this session at `6fac218`:

- `internal/mcpserver/server.go:61`: `ateam_state`'s `action` enum is `pickup, handoff, read_handoff, debt, mode, spec_queue, spec_check, board`; `server.go:62-77` its other properties (no `milestone`).
- `server.go:344-350`: `pickup` and `board` refresh with `RefreshWithBestEffortSync(ctx, root, 30s)`; other actions use `Refresh(ctx, root, false)`. `server.go:356-470`: the action switch; `default` is `unsupported action`.
- `ateam doctor` reports `mcp_schema_tokens: 269` (limit `< 300`, `openspec/specs/harness/spec.md:56-63`).
- `cmd/ateam/main.go:522-575` `runStateSync`: `Refresh`, `SyncForgeBoard`, `SyncForgeMilestones`, `MergeForgeCards`/`SetForgeMilestones` under `Update`, then `SyncCommitStatuses` when enabled, whose error is a warning; prints `{"synced","forge","statuses"}`. Its comment says only this command and handoff posts write commit statuses.
- `main.go:596-624` `runStateNext`: `RefreshWithBestEffortSync`, `ComputeNextIn(milestone)`, prints `Format()`, warns on `BoardSyncError`, exits 1 on not-synced, unknown or ambiguous milestone. `main.go:626-641` `runStateQueueCheck`: same shape, exits 1 when unavailable.
- `main.go:38-43`: `run` takes `os.Getwd()` then `findRepoRoot`; `main.go:323` (`state pickup`) and `internal/hook/hook.go:178` call `os.Getwd()` again for the nested-state notice.
- MCP already takes `dir` (a checkout root, `docs/mcp.md:95`), so MCP needs no `-C`.
- `.agents/skills/coordinate/SKILL.md:14`: step 1 runs `ateam state sync`, `next`, `queue-check` as separate commands but says nothing about chaining or where they run; `SKILL.md:18` already splits `date +%s` from `hc run`, so `.agents/hosts/herdr.toml:31` has no `$(...)` to remove.
- `docs/adoption.md:269-310` (#636, merged at `59afa83`): agy settings with `command(ateam)`, `command(gh)`, `command(hc)` allow rules.

## Goals / Non-Goals

Goals: a coordinator's loop runs as MCP calls or single prefix-clean commands. Non-goals: a third tool, `--forge` over MCP, host manifests, agy's sandbox (#539).

## Decisions

### D1. Add `sync`, `next`, `queue_check` and `milestone` to `ateam_state` (recommended)

- **A (recommended):** three enum values plus `"milestone":{"type":"string"}`, about 60 bytes, so roughly 284 tokens. Cost: ~40 lines plus tests. Forecloses: about 15 tokens of budget headroom.
- **B:** reuse `scope` for the milestone title. Saves ~8 tokens; overloads a field whose enum would reject titles. Rejected.
- **C:** nothing; coordinators keep shelling out (the #642 status quo).
- Adopter seam: an MCP client sees three new actions after restart; nothing changes for callers who do not use them.

### D2. MCP `sync` = CLI `sync`, commit statuses included (recommended)

- **A (recommended):** move `main.go:522-575` into one `internal/state` function returning the same output map and a warning; both callers print it. Forecloses nothing; the comment naming who writes statuses gains MCP sync.
- **B:** MCP sync skips statuses. Cheaper by a branch, but a coordinator moved to MCP silently stops refreshing `ateam/*` statuses.
- Adopter seam: with `commit_statuses` off (the default), identical either way.

### D3. Global `-C <dir>` via `os.Chdir` (recommended)

- **A (recommended):** in `run`, when `args[0]` is `-C`, require a value naming an existing directory, `os.Chdir` to it, drop both args, continue. Every later `os.Getwd` (`main.go:323`, `hook.go:178`) sees it, as with `git -C`. Errors exit 2 before any command. Cost: ~15 lines.
- **B:** thread a `cwd` through `run` only. Smaller blast radius, but the two later `os.Getwd` calls would still read the shell's folder and print a wrong nested-state notice.
- **C:** no flag; MCP's `dir` covers MCP users only.
- Only the leading position is accepted (`ateam -C d state sync`), as `git` does; `-C` after the subcommand stays that subcommand's argument. Adopter seam: purely additive.

### D4. Skill and docs: prefix-clean rule; keep #636's allow list (recommended)

- **A (recommended):** coordinate step 1 says: prefer the `ateam_state` actions with `dir` when the MCP server is connected; otherwise run each `ateam`, `gh` and `hc` command alone, from the coordinator worktree or with `ateam -C`, never joined by `&&`, `;`, `|`, a redirect or `$(...)`. `docs/adoption.md` gains one line on why chains still prompt.
- **B:** also narrow `command(gh)` to read/comment/edit subcommands. About ten more rules; `gh api` can still merge, so the narrowing is cosmetic.

## Risks / Trade-offs

- MCP `next`/`queue_check` block up to 30 s on a forge sync, as `pickup` already does.
- Moving the sync body risks a behaviour drift; the existing CLI sync tests guard it.

## Migration Plan

None: additive. An MCP client sees the new actions after its server restarts.

## Open Questions

None beyond D1–D4, each with a recommended option.
