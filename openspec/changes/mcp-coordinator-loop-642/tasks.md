# Tasks: mcp-coordinator-loop-642

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Move `runStateSync`'s body (premise: `cmd/ateam/main.go:522-576`: Refresh, `SyncForgeBoard`, `SyncForgeMilestones`, `MergeForgeCards`, `SyncCommitStatuses`) into one `internal/state` function the CLI and MCP both call. Accept: `ateam state sync` output and exit codes unchanged (existing tests); a status error stays a warning.
- [ ] 2.2 `ateam_state` gains `sync`, `next`, `queue_check` and `milestone` (premise: enum `internal/mcpserver/server.go:61`; `runStateAction` switch `server.go:356-470`; CLI semantics `main.go:596-640`). `next` and `queue_check` use `RefreshWithBestEffortSync` like `pickup` (`server.go:344`), append the forge-sync warning, and are a tool error exactly where the CLI exits 1. Accept: one test per action and per error case (unknown milestone, not synced); `EstimateSchemaTokens` stays `< 300`.
- [ ] 2.3 `ateam -C <dir> …` (premise: `run` resolves `cwd` with `os.Getwd` then `findRepoRoot`, `main.go:38-43`). A missing value, a missing folder or a file is exit 2 with a message before any command runs. Accept: tests for each, and one showing `-C <worktree> state …` acts on the worktree root.
- [ ] 2.4 Docs and skill: coordinate skill step 1 (`SKILL.md:14`) names the MCP actions and the prefix-clean rule; `docs/mcp.md:93` lists the new actions; `docs/adoption.md:305` gains the chain line; `ateam --help` lists `-C`. Accept: `ateam doctor --check` parity green; `task test:spec` green.
- [ ] 2.5 Spec delta applied at archive; `task verify`, `ateam doctor --check` green; evidence (mutations, generated-checks decision) recorded here. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
