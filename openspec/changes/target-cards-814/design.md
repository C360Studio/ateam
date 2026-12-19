# Which merge evidence can prune use?

## Round-limit read

PR #816, base `5e7c69b77d99a1fa6535dcafc622f077eed5a0ca`, head `3bc95271765ffb27bc0f99588fd2c75396f3bd91`. File references use this head unless marked base. Launch settings as supplied for this read:

| Role | Provider | Model | Effort |
| --- | --- | --- | --- |
| Architect | codex | gpt-6.2-astra | high |
| Developer | claude | opus | medium |
| Reviewer | codex | gpt-6.3-astra | medium |

**Do the open findings share a mechanism?** Yes. All three are the same head change. Git found the old worktree head was an ancestor. While prune was reading the forge, pickup saved a new head with the old counts and positive ancestry. The final locked update reloaded that combination. A merged PR at the old SHA then produced `merged via #5`. A missing card or a replaced target produced `merged (ancestor of main)`. Two paths need no target switch. The final live-head check agrees with the new SHA because it is already in the cache. The reviewer observed that base kept the new commit in all three cases. See `internal/state/state.go:1352`, `internal/state/state.go:2940`, `internal/state/state.go:2519`, `internal/state/state.go:2539`, and `internal/state/prune.go:245`. [Round 3](https://github.com/C360Studio/ateam/pull/816#issuecomment-7874415499)

**Is that mechanism needed?** Prune needs Git ancestry to recognize a genuine ancestor with no PR. It has no need to persist a second merge fact. The spec asks for the observable label, including the same-head exception. Base already reads counts from Git and has a merged flag used by the board. The PR adds a boolean with neither of the commits that made it true. See `openspec/changes/target-cards-814/specs/harness/spec.md:24`, base `internal/state/state.go:3135`, `ui/src/lib/board.ts:499`, and `internal/state/state.go:554`. [Judge’s ruling](https://github.com/C360Studio/ateam/pull/816#issuecomment-7874435243)

**What is the smallest design that preserves base behavior and protects new work?** Keep the target checks. Remove `ancestor_of_main`. For branch prune, accept a currently eligible merged PR at the worktree commit, or establish ancestry in Git for the worktree and local default commits being judged. Keep the worktree if neither proves a merge. Apply the same rule to preview and execution, with the existing keep reasons and safety checks. A display label or a prior merge flag alone cannot authorize removal. See `internal/state/prune.go:32`, `internal/state/prune.go:94`, `internal/state/prune.go:210`, and `internal/state/prune.go:311`.

### Context

Rounds 1 and 2 are closed at this head. Round 1 found stale cards in the final save, an unconfigured provider supplying linked cards, and a switched secondary forge dropping out of automatic sync. Round 2 found a merge conclusion could survive even after its only supporting card disappeared. The developer’s fixes and retained probes are recorded in `openspec/changes/target-cards-814/tasks.md:13` and `internal/state/forgettargets_test.go:645`. Round 3 broke the assumption that the heads stay fixed during that final save. [Round 1](https://github.com/C360Studio/ateam/pull/816#issuecomment-7873897971) · [First invariant note](https://github.com/C360Studio/ateam/pull/816#issuecomment-7874037669) · [Round 2](https://github.com/C360Studio/ateam/pull/816#issuecomment-7874140571) · [Second invariant note](https://github.com/C360Studio/ateam/pull/816#issuecomment-7874318409)

### Goals / Non-Goals

Preserve the approved target-switch behavior across refresh, publish, linked caches and every post-refresh reader. The board can edit a target while a read is in flight. Keep that case until #807 lands. The owner assigned the cross-host origin change without a committed forge list to #818 and the pre-refresh review-request lookup to #819. See `openspec/changes/target-cards-814/proposal.md:12`, `openspec/changes/target-cards-814/proposal.md:40`, and `internal/state/forgettargets_test.go:424`.

### Decisions

**Recommended — check Git where prune decides.** Resolve the worktree commit and the selected local default ref to full commit IDs. Reuse the existing default selection, including configured names and local main/master fallback. For an eligible branch without a matching merged PR, a successful Git ancestry check on those two IDs can establish a merge. Preserve the no-card equal-head result `no commits yet`, open-PR precedence and the closed-without-merge keep. Missing refs, ambiguous IDs and failed Git reads supply no ancestry. A squash merge at the exact eligible PR head still works with no local default ref. See `internal/state/state.go:2502`, `internal/state/state.go:2532`, `internal/state/state.go:3139`, and `internal/state/prune.go:317`.

Use this evidence before issuing an approval line or removing anything. If the worktree or the default ref used for ancestry has moved by the final check, keep it or recompute against the new pair. Preserve the detached review checkout’s separate closed-PR/head rule, dirty and ownership checks, preview pins and expected-value branch deletion. The cost is a bounded local Git lookup for branch candidates that need ancestry. Session-start and other cache-only callers keep their fast display path. Adopters keep the same command and settings. See `internal/state/prune.go:21`, `internal/state/prune.go:63`, `internal/state/prune.go:210`, and `internal/state/prune.go:258`.

For cache displays, derive the existing `merged_into_main` from eligible cards and the Git snapshot. A successful count with zero ahead and positive behind describes a strict ancestor. Two zero counts alone can also mean the count failed. When a head-only update changes a branch or commit, discard its old counts and derived merge result. When it changes the default commit, discard dependent counts for all worktrees. Equivalent short and full spellings of one commit preserve the snapshot. Recompute PR conclusions from the eligible cards, including when the linked cache supplied the only old card. Consumers that only have a saved snapshot can display it without spawning Git. Actual prune obtains its own evidence even if the displayed conclusion is stale. See `internal/state/state.go:935`, `internal/state/state.go:1353`, `internal/state/state.go:2950`, `internal/state/state.go:3173`, and `ui/src/lib/board.ts:475`.

**Alternative — carry the Git comparison through one refresh in memory.** Snapshot both resolved commit IDs and the count result. Reuse the comparison only if both IDs still match at judgment, and repeat it when either changes. This also removes the persisted ancestry field and can save repeated Git calls on stable heads. It requires passing the comparison across the locked reload and handling calls that start with only a loaded state. Adopters get the same outcomes, but a new caller must acquire or validate that evidence. A bare boolean would reintroduce the round 3 failure. See `internal/state/state.go:2839`, `internal/state/state.go:2940`, and `cmd/ateam/main.go:403`.

### Risks / Trade-offs

Keep invalidation at the existing write boundaries. Forget the old provider’s cards, milestones, target label and freshness after refreshing config, before labeling a successful publish, and on the current state in the final locked save even if every fetch failed or was superseded. Recompute card-derived handoff and worktree conclusions in returned and saved state. This preserves legitimate same-target closed cards beyond the listing cap and prevents an old card from inheriting a new target’s identity. See `internal/state/state.go:2142`, `internal/state/state.go:2173`, `internal/state/state.go:2223`, `internal/state/state.go:2862`, and `internal/state/state.go:2940`.

A linked cache must be newer and match an actually configured provider’s target. For an unlabelled linked cache, use its own saved settings to identify its read. A previously synced secondary keeps its scheduling entry with zero freshness and is retried after failure. A never-used secondary keeps its existing scheduling behavior. See `internal/state/state.go:2445`, `internal/state/state.go:2151`, and `internal/state/state.go:2903`.

### Migration Plan

The developer revises the proposal, task premises and acceptance checks for the design track and obtains fresh approval at the new digest before implementation. Existing caches require no user migration. Disregard any saved ancestry bit or legacy merged flag as authority for prune. Keep the existing board field as a derived display value. See `.agents/contracts/architect.md:11`, `.agents/protocol.md:28`, and `ui/src/lib/board.ts:499`.

| Acceptance check for the developer and independent reviewer | Observable result |
| --- | --- |
| Keep the proposal’s four scratch cases and post-refresh reader checks (`openspec/changes/target-cards-814/proposal.md:21`, `internal/state/forgettargets_test.go:291`). | Both checkouts and the remote branch survive. Prune gives both keep reasons. Pickup, review requests, handoffs, commit statuses and board use only eligible cards. |
| Retain round 1’s in-flight replacement/removal, linked one-off, and secondary failure/recovery controls (`internal/state/forgettargets_test.go:424`, `:501`, `:557`, `:585`). | Returned and saved state discard stale data. A matching newer linked cache still works. Previously synced secondaries recover and never-used ones stay idle. |
| Retain all 16 round 2 histories combining local/remote-only default, caller/linked-only cards, replacement/removal and arriving/failed fetch (`internal/state/forgettargets_test.go:647`, `:716`). | Returned and saved state agree on the label and merge conclusion. Prune keeps the unmerged branch even with unknown counts. Assert behavior independently of the removed field. |
| Reproduce round 3 with an open PR on a genuine old ancestor. Pause pickup after refresh. During prune’s forge read, commit in the linked tree and finish pickup. Repeat with the old PR merged, card absent and target replaced (`internal/state/state.go:1377`, `internal/state/forgettargets_test.go:460`). | A fresh Git comparison proves the new commit is ahead. In each history, plain dry-run omits its SHA from approval and execution in a disposable repo retains the checkout and branch. Base kept all three. |
| Move only the local default so the old ancestry becomes false. Include an unchanged strict ancestor, equal default head without a card, equivalent short/full IDs, failed counts and exact merged PR controls (`internal/state/state.go:493`, `internal/state/forgettargets_test.go:739`, `internal/state/prune.go:311`). | A moved default cannot authorize deletion from its old result. Genuine ancestors and exact merged PRs remain eligible under existing safeguards. The equal-head branch reads `no commits yet`. Unknown evidence alone keeps the checkout. |

### Open Questions

**Owner approval required.** Adopt the recommended prune-time Git check, or carry the commit pair through refresh? I recommend the prune-time check because the command can resolve the commits itself and existing caches need no new authority. The prior approval covers the target behavior. This design changes the digest (`openspec/changes/target-cards-814/proposal.md:2`, `.agents/protocol.md:28`).

This read compared source and recorded reproductions. The proposed behavior still needs implementation and independent verification. Until then the round 3 deletion risk remains.
