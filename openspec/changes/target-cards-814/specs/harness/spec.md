## MODIFIED Requirements

### Requirement: Dual-forge GitHub and Gitea state sync

`ateam` SHALL support both GitHub (`gh` CLI and REST API) and Gitea (`/api/v1` REST API) for listing issues, pull requests, and bootstrapping standard workflow labels (`type:epic`, `status:needs-decision`, `status:blocked`, `class:flake`).

#### Scenario: Gitea API sync

- **WHEN** a repository is configured with a Gitea remote or `GITEA_URL`
- **THEN** `ateam` maps Gitea issues and pull requests into unified board cards (`needs-decision`, `backlog`, `in-progress`, `in-review`, `blocked`, `done`)

#### Scenario: Reconciled bounded forge queries

- **WHEN** a configured forge is synchronized or pickup/board queries request its state
- **THEN** Synchronization SHALL reconcile the synced provider's cards into the board, dropping legacy demo cards and stale remote cards for that provider
- **AND** it SHALL preserve legitimate local dashboard cards, cards from the other forge, hold reasons on matching card IDs, and decision summaries only as the scenario *A decision removed from an issue leaves the cache* allows
- **AND** it SHALL record `board_synced_at`, reject partial issue/PR failures, and permit a comment-free fallback when optional comment expansion fails
- **AND** explicit `pickup` and `board` queries SHALL attempt a bounded remote forge sync when configured (falling back to cache on failure) and surface sync timestamp and fallback status in both `pickup` and `board` responses.

#### Scenario: Worktree PR status labels and stale forge cache caveat

- **WHEN** `WorktreePRStatus` or `BuildPickupSummary` renders worktrees from `.ateam/state.json`
- **THEN** when a linked worktree's own `.ateam/state.json` holds a newer forge sync timestamp for a provider than the current state's `SyncedAtFor`, read from the repository the current state is configured for, its PR cards for that worktree's branch are consulted with that newer timestamp
- **AND** a worktree with no PR card on the board or in a newer linked-worktree cache (and not `main`/`master`/`detached` or an ancestor of `main` with `ahead == 0`) is labeled `PR unknown (cache predates branch)` when the supplying forge cache timestamp is non-zero and predates the worktree's `HEAD` commit timestamp (`head_committed_at`), and otherwise `no PR` rather than `unmerged`
- **AND** when the supplying forge cache timestamp (`SyncedAtFor` for the matched card's provider, or the active forge for `no PR` / `PR unknown (cache predates branch)`) is at least `10m` old, PR/forge-derived worktree labels append `(cache <age>)` (e.g. `open PR #64 (cache 4h)`, `no PR (cache 4h)`, `PR unknown (cache predates branch) (cache 4h)`, `merged via #57 (cache 4h)`)
- **AND** `Worktrees:` then prints `labels from forge cache synced <age> ago; run ateam state pickup`, and live git-derived fields (`head`, `dirty`, `ahead`, and `default branch` / `detached` / `merged (ancestor of main)` / `no commits yet`) carry no cache caveat
- **AND** a detached checkout is labeled `detached` on every surface, including after a live head read that names it `HEAD`, and a branch with no PR card whose head equals the `main` head is labeled `no commits yet` rather than `merged (ancestor of main)`

#### Scenario: Open work is never capped

- **WHEN** a forge holds more than 50 open issues or more than 50 open pull requests
- **THEN** synchronization SHALL list every open issue and pull request (GitHub `--state open` with a limit of 1000; Gitea `state=open`, page by page until an empty page or a page that adds no new numbers)
- **AND** it SHALL list at most the 50 most recently updated closed ones (Gitea closed issues: the 50 newest, since the issues endpoint cannot sort), merged by number with the closed copy winning
- **AND** so a worktree on an old open pull request's branch is labelled `open PR #<n>` and never `no PR`, and one on a just-merged old pull request is labelled `merged via #<n>` once GitHub's search index holds the merge (until then a sync may briefly label it `no PR`)
- **AND** the list queries for one forge SHALL run concurrently, so the sync fits the 10s per-forge best-effort sync budget
- **AND** the pickup summary's `synced` line names the closed-item cap

#### Scenario: A merged or closed pull request with a local worktree outlives the closed cap

- **WHEN** a cached `done` pull request card of the synced provider, read from the repository still configured for it, is absent from a sync (it left the 50 most recently updated closed items) and its branch is the branch of a worktree in `git worktree list` or of a handoff slot in the cache
- **THEN** reconciliation SHALL keep that card as last observed, so the worktree keeps its `merged via #<n>` or `closed without merge (#<n>)` label and a handoff about that pull request still reads stale with `PR #<n> is closed/merged`
- **AND** a worktree on a merged pull request's branch stays eligible for `ateam state prune` under its existing safety checks, while one on a branch closed without merge stays ineligible, with or without `--force`
- **AND** a later sync that returns the card's ID replaces it, and a cached `done` card whose branch has neither a worktree nor a handoff slot, and every cached open card absent from the sync, are still dropped

#### Scenario: A decision removed from an issue leaves the cache

- **WHEN** a sync returns a card that carries no decision summary while the cached card with the same ID carries one
- **THEN** reconciliation SHALL keep the cached summary only when the sync could not have read it: the returned card is an open issue whose comments the sync did not fully read (`comments_unread`), or a closed issue (closed issues are listed without comments)
- **AND** otherwise it SHALL keep only the `resolved -> <column>` marker reconciliation writes when a card leaves `needs-decision`, and not even that once the returned card is in `needs-decision` again, so `ateam state queue-check` stops reporting Q3 after the decision line is removed or the label is re-added

#### Scenario: Gitea without a target does not call tea

- **WHEN** the forge is Gitea and neither the git remote nor saved forge settings name a base URL, owner and repository
- **THEN** synchronization SHALL return an error naming `GITEA_URL`, a Gitea remote or saved forge settings, without running the `tea` CLI, and pickup SHALL fall back to the cache

#### Scenario: Cards of a repository no longer configured are forgotten

- **WHEN** the repository a provider's cache was read from is no longer the one configured for that provider, because the committed settings, the board's forge settings or the git origin changed or the provider was removed, and `ateam` next refreshes its state or records a forge read
- **THEN** that provider's cached cards, milestone counts and sync time SHALL be dropped before any of them is read, whether or not a sync of the new repository then succeeds, while local cards and the other provider's cards stay
- **AND** `ateam state prune` SHALL remove no worktree, branch or review checkout because of a pull request of the previous repository, and SHALL list each with its keep reason
- **AND** pickup, handoff staleness, commit statuses, review requests and the board SHALL not use the previous repository's cards
- **AND** a linked worktree's own cache read from another repository SHALL supply no card

#### Scenario: A review request uses only its own repository's cached pull request

- **WHEN** `ateam review request <n>` runs while the cache holds a pull request `<n>`
- **THEN** the command SHALL identify the repository the pull request is read from: on GitHub the one `gh` names for pull request `<n>`, on Gitea the one the request resolves to
- **AND** a card read from another repository than that one, or than the one configured, SHALL neither stop the round nor supply the cached review record, also when the local state scan fails
- **AND** a card of that repository SHALL still enforce the stop after the third rejecting review, also when origin is a fork or absent and another remote names the configured repository
- **AND** on Gitea, when only the address differs and the owner and repository are the same, the card SHALL enforce that stop with a message naming both addresses, and SHALL supply no review record

#### Scenario: A review request that cannot check its cached pull request launches nothing

- **WHEN** `ateam review request <n>` runs and the state cache cannot be read, or the cache holds a pull request `<n>` and the read that names its repository fails or names none, or the committed settings cannot be read
- **THEN** the command SHALL name the error, exit 2 and launch nothing
