# Tasks: mcp-claimed-worktree-534

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 `dir` argument (D1). Premise: `internal/mcpserver/server.go:51-92` (schema), `:256-304` (args, refresh), `:430-453` (task tool); `internal/state/state.go:214-261` (`mcpCandidateRoots`). Accept: `dir` naming a linked worktree makes `pickup` print that worktree's branch and `handoff` save under `<agent>@<worktree branch>` in the worktree's cache; `dir` naming a subdirectory, a path outside the repository, or a missing path returns `isError` with cache and `writer.json` byte-identical; `ateam_task {"target":"list","dir":<wt>}` lists the worktree's Taskfile; `task mutate:check` detection on dropping the membership check and on ignoring `dir`.
- [ ] 2.2 Lease guard (D2). Premise: `internal/state/state.go:721-750` (`isCallerActiveWriterLease`), `:1415` (lease path), `internal/hook/hook.go:122-127`. Accept: with the caller's lease only in a linked worktree and no `dir`, `handoff` returns `isError` naming that worktree and saves/posts nothing, `pickup` appends the warning line; with `dir` equal to the launch root, no refusal; with no lease, two matching leases, or another session's lease, no warning; `task mutate:check` detection on each branch. Live check: after a turn in the claimed worktree, `.worktrees/<wt>/.ateam/writer.json` names this session (records whether Claude Code hooks follow `cd`).
- [ ] 2.3 Schema budget stays `< 300` (`TestMCP...` token check, `ateam doctor`).
- [ ] 2.4 Docs: `.agents/skills/pickup/SKILL.md:14` and `.agents/skills/handoff/SKILL.md:14` name `dir` for a worktree session; `docs/mcp.md` tool section; harness spec delta. `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit; arm auto-merge on the coordinator's message.
