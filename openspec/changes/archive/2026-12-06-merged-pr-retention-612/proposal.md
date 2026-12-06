# Proposal: merged-pr-retention-612
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:d1d9bb5003e5

## Track

`quick`: it adds no Requirement (one scenario on the existing `harness` Requirement *Dual-forge GitHub and Gitea state sync*), touches one capability, adds no exported surface (no command, flag, file or setting), and touches no gate file, boot path or durability path (`internal/state/state.go` and its tests only).

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. The cache keeps the last observed merged or closed pull request card while a worktree or handoff slot references its branch** (recommended). This keeps its label (`merged via #<n>` or `closed without merge (#<n>)`) and the staleness of a handoff about it after it drops out of the 50 newest closed items a sync reads. For a merged pull request, retention keeps it eligible for `ateam state prune`, subject to prune's existing safety checks; a worktree on a branch closed without merge stays ineligible, and prune does not change. The card is dropped once no worktree or handoff slot names the branch. The other option raises or removes the closed cap; that makes every sync slower and still loses the card once enough newer pull requests close.
- **D2. A kept card is not fetched again** (recommended). The retained card remains the last observed snapshot; a later sync returning that ID replaces it normally, so a reopened pull request reads open again. The other option fetches each such pull request by number on every sync, one extra forge call per old worktree.

## Why

#612, from the 2026-12-03 whole-repository review (reproduced): a sync without the card turned `merged via #5` into `no PR`; `prune` then kept it as `no PR` even with `--force`, and the handoff's stale reason `PR #5 is closed/merged` disappeared. `MergeForgeCards` (`internal/state/state.go:2024-2029`) drops every cached card of the synced forge that the sync did not return, and the sync reads at most 50 closed items (`forge.go:497`); in this repository 50 pull requests close in a few days. It fails safe (the worktree is kept), but the Close rule's cleanup cannot be done with the tool and a dead handoff shows as live.

## What Changes

1. `state.go` `MergeForgeCards`: keep a cached `done` pull request card of the synced forge that the sync did not return when its branch is a worktree branch or a handoff slot's branch. Prune is unchanged.
2. A history test against a reference model: sync with the card, sync without, label, prune, handoff staleness, for a merged and a closed-without-merge pull request; a scenario on the `harness` Requirement.

## Scope & Non-Goals

- **In-bounds:** `internal/state/state.go`, its tests, this change's spec delta.
- **Non-goals:** the closed cap itself; open cards absent from a sync (still dropped); issue cards; linked-worktree caches, which already supply their own newer cards (`branchPRCardsForWorktree`).

## Definition of Done

- The history test above, shown able to fail by `task mutate:check` (`detection`).
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
