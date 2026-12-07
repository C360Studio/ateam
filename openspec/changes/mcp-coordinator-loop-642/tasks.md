# Tasks: mcp-coordinator-loop-642

## 1. Approval

- [x] 1.1 Owner approves the proposal and design: judged under hold-my-beer by codex (gpt-6-astra, medium) at sha256:de2ee4a7568d, D1–D4 option A (https://github.com/C360Studio/ateam/pull/707#issuecomment-7493115684).

## 2. Implementation

- [x] 2.1 Move `runStateSync`'s body (premise: `cmd/ateam/main.go:522-576`: Refresh, `SyncForgeBoard`, `SyncForgeMilestones`, `MergeForgeCards`, `SyncCommitStatuses`) into one `internal/state` function the CLI and MCP both call. Accept: `ateam state sync` output and exit codes unchanged (existing tests); a status error stays a warning.
- [x] 2.2 `ateam_state` gains `sync`, `next`, `queue_check` and `milestone` (premise: enum `internal/mcpserver/server.go:61`; `runStateAction` switch `server.go:356-470`; CLI semantics `main.go:596-640`). `next` and `queue_check` use `RefreshWithBestEffortSync` like `pickup` (`server.go:344`), append the forge-sync warning, and are a tool error exactly where the CLI exits 1. Accept: one test per action and per error case (unknown milestone, not synced); `EstimateSchemaTokens` stays `< 300`.
- [x] 2.3 `ateam -C <dir> …` (premise: `run` resolves `cwd` with `os.Getwd` then `findRepoRoot`, `main.go:38-43`). A missing value, a missing folder or a file is exit 2 with a message before any command runs. Accept: tests for each, and one showing `-C <worktree> state …` acts on the worktree root.
- [x] 2.4 Docs and skill: coordinate skill step 1 (`SKILL.md:14`) names the MCP actions and the prefix-clean rule; `docs/mcp.md:93` lists the new actions; `docs/adoption.md:305` gains the chain line; `ateam --help` lists `-C`. Accept: `ateam doctor --check` parity green; `task test:spec` green.
- [x] 2.5 Spec delta applied at archive; `task verify`, `ateam doctor --check` green; evidence (mutations, generated-checks decision) recorded here. Gate files: this change will touch none.
  Evidence at `fd64f3a`: `task verify` exit 0; `ateam doctor --check` exit 0; `mcp_schema_tokens` 284 (< 300). Tests: `TestMCPNextAndQueueCheckMatchCLI` (literal CLI texts for the same cache as `TestStateNextUnresolvedMilestoneFails`: named, unknown and ambiguous milestone, no milestone, queue findings), `TestMCPNextAndQueueCheckUnsyncedAreErrors` (not synced is a tool error carrying the sync warning; a failing `gh` makes `sync` a tool error), `TestMCPSyncReportsLikeCLI`, `TestDirFlagRejectsBadFolderBeforeRunning` (no value, empty, missing, a file: exit 2, no cache written), `TestDirFlagActsOnLinkedWorktree` (a real `git worktree add`; the worktree's cache changes, neither the main checkout's nor the shell folder's). `TestQuotedCommandsParse` learned the leading `-C <dir>`. Mutations (`ateam mutate`, overlay), all `detection`: `os.Chdir` skipped; `next` tool error dropped; `NextResult.Failed` without the unknown-milestone prefix; `queue_check` sync warning dropped; `next`/`queue_check` without the best-effort sync. Generated checks: not used. `-C` is one fixed leading token pair, not a grammar, and the examples cover each rejection and the success; `next`/`queue_check` reuse `ComputeNextIn`/`ComputeQueue`, whose own tests cover their inputs. Not covered: the sync body move is guarded by the existing CLI sync and commit-status tests, not a new MCP commit-status test.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
