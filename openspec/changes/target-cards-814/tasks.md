# Tasks: target-cards-814

## 1. Approval

- [x] 1.1 Owner approves `proposal.md`.

## 2. Implementation

- [x] 2.1 Forget another target's cards (premise: `refreshForgeConfig` in `internal/state/state.go` changes the target but leaves `Cards`; `MergeForgeCards` keeps a done PR card whose branch is checked out, `keepDonePR`, whichever repository it came from). One function, called in `refreshLocal` after `refreshForgeConfig` and in `PublishForgeRead` before it records the new label, drops the provider's cards, milestones, label and sync time when `ForgeSyncTarget` is not `forgeTargetKey` of the configured forge. Accept: after a switch, with the sync failing and with it succeeding, for each place a target is configured, `Prune` removes neither a branch worktree nor a review checkout whose head is a PR merged in the old repository, and prints a keep reason; the same when the settings move to the other provider; cards of an unchanged provider, local cards and an unlabelled cache stay; a target that differs only in what `forgeTargetKey` folds drops nothing.
- [x] 2.2 Judge a linked worktree's cache by this checkout's target (premise: `branchPRCardsForWorktree` calls `wtState.SyncedAtFor(wtState.forgeConfigForProvider(p))`, its own target). Label an unlabelled linked cache from its own settings first. Accept: a linked cache newer than ours but read from the old repository gives no label and no removal; one read from our repository still supplies the newer label (existing #381 tests unchanged).
- [x] 2.3 Cover the remaining readers after a switch, a state refresh and a failed sync: pickup's worktree lines, `WorktreeSessions`, handoff staleness and labels, `HandoffCommitStatuses`, `reviewRequestDone` as pickup's `Review requests:` block uses it, `BoardView`. They need no code of their own. Not covered: a reader that loads the cache before that refresh, as `ateam review request` does (#819). Accept: one table test, failing on today's code.
- [x] 2.4 Mutation checks on each changed rule, the generated-checks decision, `task verify` and `ateam doctor --check`; evidence recorded here, with the four scratch cases replayed on the built binary.

Evidence (`internal/state/state.go`, tests in `internal/state/forgettargets_test.go`):

- Function: `forgetOtherTargets`. An empty recorded label is never stored, so it has no check for one; an unlabelled provider has no entry to visit.
- 2.1: `TestPruneIgnoresThePreviousRepository` (settings, board and origin; each sync writer, the board's sync button included; sync failing and working), `TestPruneIgnoresARemovedProvider`, `TestForgetOtherTargets`. 2.2: `TestLinkedCacheOfAnotherRepository`. 2.3: `TestReadersAfterATargetSwitch`. Each first shows the old answer before the switch.
- Mutation checks, 12 mutants in 15 runs, all `detection`: the function switched off (four tests), each of its two calls removed, cards kept, every provider's cards dropped, dropped for a matching target, label kept, milestones kept, sync time key deleted, nil map guard removed, linked cache judged by its own target, unlabelled linked cache not labelled. Two early survivors were fixed: the board's sync button had no test, and a check for an empty label was dead code and is gone.
- Generated checks: not used. The inputs are small closed sets (three places a target is set, four writers, two sync outcomes) and the tests run their combinations; target identity itself keeps its field table, `TestForgeTargetKeyFields`.
- The four scratch cases on the built binary: prune keeps both worktrees and the remote branch in each, printing `no PR` and `head is not PR #6's head in the forge cache`, after the warning when the sync fails. The same script on `b98bd1f` removes them.

## 3. Close

- [ ] 3.1 After merging `main`, rebuild the spec delta from `main`'s current Requirement. After the approving review record, archive this change in a document-only commit.
