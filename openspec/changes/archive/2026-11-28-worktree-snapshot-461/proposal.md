# Proposal: worktree-snapshot-461
Approved-by: Coby Leuschke (2026-11-28) sha256:b3874613ce41

## Track

`quick`: it modifies one existing harness Requirement (one scenario gains one keep case) and adds none, touches one capability, adds no exported surface, and touches no gate file or boot path. Prune only keeps more worktrees after this, never removes more.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A worktree whose `git status` fails or times out shows `dirty=unknown`, not `dirty=false`.** Today a corrupt index or a slow disk reads as clean: pickup marks it a prune candidate, the dry run says `would remove`, and handoffs record it clean. After this, prune keeps it as `dirty state unknown`, the rule the spec already states.
- **When `git status` fails in the checkout you run from, it counts as dirty** (recommended: handoffs and their commit status then say "uncommitted changes" instead of a green clean handoff, and the git error is listed as its dirty file). The other option is a new `dirty_unknown` field read by pickup, handoffs and the board, which is more code for the same caution.
- **With no `default_branch` set, ahead/behind and `merged (ancestor of main)` count against `main`, or `master` when there is no local `main`** (recommended: today they always use `main`, so in a `master` repository every worktree reads `ahead=0 behind=0` and never `merged`). The other option is to count only against the branch whose `origin/` ref exists, which gives no counts in a repository without a remote.
- **`ateam state prune` never tries the main working tree.** Today, when the root checkout is on a merged `claude/…` branch, prune tries to remove it, `git` refuses, and prune exits 1. After this it prints `kept <branch>: main working tree`.

## Why

#461, from the whole-repository review at `review/whole/2026-11-28-7629666`. `runGitOutput` returns `""` on any error, including its 2 s timeout, so `SnapshotGit` (`internal/state/state.go:2843`, `:2886`) reads a failed `git status` as clean; `:2891` counts ahead/behind against `defaultBranchLabel("")`, which is `main`; `PruneVerdict` (`internal/state/prune.go:25`) never excludes the first `git worktree list` entry. All three are reproduced in the issue.

## What Changes

1. `SnapshotGit` sees the `git status` error: a worktree's `Dirty` stays nil, and the root's `Dirty` is true with the failure in `DirtyFiles`.
2. Worktree ahead/behind counts against the local default branch resolved from `main`, then `master`, when `default_branch` is unset.
3. `PruneVerdict` keeps the main working tree; harness spec delta adds it to the kept cases.

## Scope & Non-Goals

- **In-bounds:** `SnapshotGit` and a `runGitOutput` variant returning the error in `internal/state/state.go`, `PruneVerdict` in `internal/state/prune.go`, their tests, the harness spec delta.
- **Non-goals:** other `runGitOutput` callers, which keep returning `""`; the 2 s timeout; the root's `ahead`/`behind` against its remote (#251), which already resolves `main` or `master`.

## Definition of Done

- Tests: a worktree with a corrupt index reads `dirty=unknown` and is kept; a root with a failed status reads dirty; a `-b master` repository with a worktree two commits ahead reads `ahead=2`, and one merged into `master` reads merged; prune of a root on a merged agent branch keeps it as `main working tree` and exits 0; each shown able to fail with `task mutate:check`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
