# Tasks: target-cards-814

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md`. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Forget another target's cards (premise: `refreshForgeConfig` in `internal/state/state.go` changes the target but leaves `Cards`; `MergeForgeCards` keeps a done PR card whose branch is checked out, `keepDonePR`, whichever repository it came from). One function, called in `refreshLocal` after `refreshForgeConfig` and in `PublishForgeRead` before it records the new label, drops the provider's cards, milestones, label and sync time when `ForgeSyncTarget` is not `forgeTargetKey` of the configured forge. Accept: after a switch, with the sync failing and with it succeeding, for each place a target is configured, `Prune` removes neither a branch worktree nor a review checkout whose head is a PR merged in the old repository, and prints a keep reason; the same when the settings move to the other provider; cards of an unchanged provider, local cards and an unlabelled cache stay; a target that differs only in what `forgeTargetKey` folds drops nothing.
- [ ] 2.2 Judge a linked worktree's cache by this checkout's target (premise: `branchPRCardsForWorktree` calls `wtState.SyncedAtFor(wtState.forgeConfigForProvider(p))`, its own target). Label an unlabelled linked cache from its own settings first. Accept: a linked cache newer than ours but read from the old repository gives no label and no removal; one read from our repository still supplies the newer label (existing #381 tests unchanged).
- [ ] 2.3 Refresh before `cachedCard` in `cmd/ateam/reviewlaunch.go` reads the cache (premise: it calls `state.Load`, so a switch since the last refresh is unseen); when the refresh fails, read the cache as today, so the three-round stop does not open on an error. Accept: after a switch, the old repository's PR of the same number neither stops a round nor supplies a record.
- [ ] 2.4 Cover the remaining readers the issue lists after a switch whose sync fails: pickup's worktree lines, `WorktreeSessions`, handoff staleness and labels, `HandoffCommitStatuses`, `reviewRequestDone`, `BoardView`. Accept: one table test, failing on today's code.
- [ ] 2.5 Mutation checks on each changed rule, the generated-checks decision, `task verify` and `ateam doctor --check`; evidence recorded here, with the four scratch cases replayed on the built binary.

## 3. Close

- [ ] 3.1 After merging `main`, rebuild the spec delta from `main`'s current Requirement. After the approving review record, archive this change in a document-only commit.
