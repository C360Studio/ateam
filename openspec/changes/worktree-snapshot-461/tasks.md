# Tasks: worktree-snapshot-461

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 An erroring `git status` is unknown, not clean (premise: `runGitOutput` `internal/state/state.go:2974-2983` returns `""` on any error; `SnapshotGit` `:2843` sets the root's `Dirty` only on non-empty output and `:2886-2887` sets each worktree's `Dirty` to `&false` on `""`; `PruneVerdict` `internal/state/prune.go:52` keeps a nil `Dirty` as `dirty state unknown`; pickup `state.go:3346-3351` renders nil as `unknown` and falls back to `st.Git.Dirty` for the current checkout; handoff `Dirty` feeds the handoff commit status `internal/state/commitstatus.go:165`). Accept: a linked worktree with a corrupt `index` snapshots with nil `Dirty`, pickup prints `dirty=unknown`, and `PruneVerdict` returns `false, "dirty state unknown"`; a root whose `git status` fails snapshots `Dirty=true` with the git error as a `DirtyFiles` entry; `task mutate:check` detection for each.
- [ ] 2.2 Ahead/behind counts against the resolved default branch (premise: `state.go:2891` counts `defaultBranchLabel(gs.DefaultBranch)+"..."+wt.Head`, and `defaultBranchLabel("")` is `main` at `internal/state/settings.go:152-157`; `fallbackDefaultBranches` is `main`, `master` at `settings.go:139`; spec "Committed team settings file" scenario "Configured default branch" says both count when unset). Accept: a `git init -b master` repository with no remote and a linked worktree two commits ahead snapshots `AheadCount=2`; a worktree at `master`'s head reads `MergedIntoMain=true`; a configured `default_branch` still counts against it alone; `task mutate:check` detection.
- [ ] 2.3 Prune keeps the main working tree (premise: `PruneVerdict` `prune.go:25-89` checks the default branch and the current checkout but not the first `git worktree list` entry, which `parseWorktrees` `state.go:2929` keeps as `Git.Worktrees[0]`; `Prune` `prune.go:174` loops over every entry). Accept: a root on a merged `claude/m` branch run from another worktree is listed `kept claude/m: main working tree`, `Prune` reports no failure, and pickup gives it no `prune candidate`; `task mutate:check` detection.
- [ ] 2.4 Harness spec delta applied at archive; `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
