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
- **AND** a detached checkout is labeled `detached` on every surface, including after a live head read that names it `HEAD`, and a branch with no PR card whose head equals the `main` head is labeled `no commits yet` rather than `merged (ancestor of main)`, or `no PR` when no worktree has the default branch checked out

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
- **THEN** that provider's cached cards, milestone counts and sync time SHALL be dropped in that step, whether or not a sync of the new repository then succeeds, while local cards and the other provider's cards stay
- **AND** `ateam state prune` SHALL remove no worktree, branch or review checkout because of a pull request of the previous repository, and SHALL list each with its keep reason
- **AND** after that step pickup, its `Review requests:` block included, handoff staleness, commit statuses and the board SHALL not use the previous repository's cards
- **AND** a linked worktree's own cache read from another repository SHALL supply no card

### Requirement: Prune finished worktrees the caller owns

`ateam state prune [--dry-run] [--agent <name>] [--force] [--only <name>@<head>]...` SHALL remove a linked worktree and its branches only when the caller's agent owns it, it is clean and labelled finished, any other session's lease reads `stale` with reason `pid exited`, no other session occupies it, and any `--only` names it at its head. It SHALL list every other linked worktree with its keep reason, warn when forge sync fell back to the cache, and mark prune candidates in pickup.

#### Scenario: A finished, clean, owned worktree is removed

- **WHEN** `claude` runs `ateam state prune` and a linked worktree on `claude/<topic>` is clean and labelled `merged via #<n>` or `merged (ancestor of main)`
- **THEN** the worktree is removed only if its live branch and head still match the refreshed state and that head is proven merged then: a merged pull request card that counts now has exactly that head, or git, asked again, finds it in the local default branch
- **AND** the local branch is deleted only while it points at that head, the remote branch is deleted only under a lease on that head (`--force-with-lease`), and one `removed <branch>: <label>` line is printed
- **AND** a worktree whose head or branch moved since the refresh, or whose head is not proven merged then (no local default branch and a failed git read prove nothing), is kept as `moved since refresh`
- **AND** a local or remote branch that moved before its deletion is kept and named, and a branch deletion that fails without the branch having moved is reported as `failed` with git's error

#### Scenario: Work committed while prune reads the forge is kept

- **WHEN** a commit lands in a linked worktree, and another `ateam` command records its new head, while `ateam state prune` is still reading the forge
- **THEN** the worktree and its branches are kept and no `approve:` line names the new commit, whether the branch's pull request was merged at the earlier head, is no longer listed, belongs to a repository no longer configured, or never existed

#### Scenario: Unsafe or foreign worktrees are kept

- **WHEN** a linked worktree is dirty, has an unknown dirty state, is labelled `ahead of merged`, `open PR`, `no PR`, `PR unknown (cache predates branch)`, or `no commits yet`, is on another agent's prefix or no agent prefix, is the current checkout, or is on the default branch
- **THEN** it is listed as `kept <branch>: <reason>` and nothing about it changes
- **AND** a worktree on a branch with no agent prefix is kept as `no agent prefix (host-created branch)`
- **AND** the main working tree (the first `git worktree list` entry) is kept as `main working tree`, whatever its branch

#### Scenario: A detached review checkout of a closed PR is removed

- **WHEN** a detached linked worktree's directory is named `<agent>-review-pr-<n>[-<suffix>]` for the caller's agent, no cached PR `<n>` on any forge is open, and its head equals the head of a closed or merged cached PR `<n>`
- **THEN** the checkout is pinned to a temporary branch, removed, and the pin deleted only while it still points at that head, so a commit landing during removal stays on the pin
- **AND** if any cached PR `<n>` is open, or no closed PR `<n>` has that head, the worktree is kept
- **AND** with or without `--force`, a checkout is kept under the same lease and handoff rules as a finished branch worktree

#### Scenario: Dry run and pickup hint

- **WHEN** `--dry-run` is passed
- **THEN** the same lines are printed with `would remove` in place of `removed`, and no worktree, branch, or remote ref changes
- **AND** when any line reads `would remove`, a last line `approve: ateam state prune --agent '<agent>' [--force] --only '<name>@<head>' ...` names each of them with its full head sha, `--force` only when it was passed
- **AND** after the `approve: ` label it is one POSIX shell command whose `--agent` and `--only` arguments are single-quoted (an embedded `'` written `'\''`), so a branch name's `$`, backticks, quotes or command separators reach `ateam` as literal text
- **AND WHEN** pickup renders a worktree the same check would remove for the current agent, its line ends with `, prune candidate)`

#### Scenario: A finished worktree another session occupies is kept

- **WHEN** a finished, clean, owned worktree (a branch, coordinator or detached review checkout) has a `.ateam/writer.json` from a session other than the caller's
- **THEN** with or without `--force` it is removable only when `ateam state writer` classifies that lease `stale` with reason `pid exited`, and any other lease keeps it as `lease <state> (<reason>); session unverified`: `stale` with reason `past ttl` (other host, other PID namespace or no recorded host), `live` or `unknown`
- **AND** an unreadable lease or `.ateam/state.json` keeps it as `writer lease unreadable: <err>` or `handoff cache unreadable: <err>`, with or without `--force`, while a missing lease file or cache keeps nothing
- **AND** without `--force`, a `pid exited` lease seen within the writer-lease TTL, or a handoff for its branch from another session written less than 30 minutes ago, keeps it as `session <id> holds the lease (<age> ago)` or `session <id> handed off <age> ago; prune after 30m or pass --force`, and pickup does not mark it a prune candidate
- **AND** a lease or handoff from the caller's own session does not keep it, while with no resolvable caller session none counts as the caller's own
- **AND WHEN** `--force` is passed, only that TTL, that handoff window and the coordinator rule are lifted; a removal that needed one of them is listed as `would remove (forced)` with `--dry-run`, and every other keep reason still holds

#### Scenario: Pickup names the owner of a host-created branch

- **WHEN** pickup renders a linked worktree whose branch has no agent prefix (made by hand or by a host, such as `feature/<topic>`)
- **THEN** its line names the agent from that worktree's handoff slot for the branch, else from its writer lease, else `owner unknown`

#### Scenario: The coordinator worktree is kept

- **WHEN** a clean linked worktree on the caller's `<agent>/coordinator` branch is labelled `merged (ancestor of main)` or `merged via #<n>`
- **THEN** without `--force` it is listed as `kept <agent>/coordinator: coordinator worktree; pass --force once the run has ended`, and pickup does not mark it a prune candidate
- **AND WHEN** `--force` is passed, the coordinator rule is lifted and it is removed under every other check of this Requirement (with `--dry-run`, listed as `would remove (forced)`)
- **AND** then no lease file or the caller's own lease imposes no lease-based keep, any other lease permits removal only when `ateam state writer` classifies it `stale` with reason `pid exited`, and the handoff window and a proven-exited lease's TTL are lifted as for any forced worktree

#### Scenario: An Antigravity tool shell resolves the caller as agy

- **WHEN** `ateam state prune` runs with no `--agent` from a shell whose environment sets `ANTIGRAVITY_AGENT` to a non-empty value and neither `ATEAM_AGENT` nor a Claude, Codex or Gemini host variable (`CLAUDECODE`, `CLAUDE_SESSION_ID`, `CODEX_SESSION_ID`, `GEMINI_SESSION_ID`)
- **THEN** the caller is `agy`, so a finished, clean `agy/<topic>` worktree is removed (with `--dry-run`, listed as `would remove`) and a `gemini/<topic>` worktree is kept as `owned by gemini`
- **AND** when `ATEAM_AGENT` is also set, its value is the caller

#### Scenario: Removal is bounded to the approved preview

- **WHEN** `--only <name>@<head>` is passed one or more times, `<name>` as prune prints it (the branch, or the directory of a detached checkout)
- **THEN** a linked worktree no `--only` names is kept as `not in the approved preview`, even when it would otherwise be removed
- **AND** a named worktree whose head is not `<head>` is kept as `moved since preview`
- **AND** a named worktree at `<head>` is removed only if every other rule of this Requirement still allows it
