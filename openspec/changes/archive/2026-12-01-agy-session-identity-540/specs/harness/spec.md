## MODIFIED Requirements

### Requirement: Default-branch handoff freshness follows the remote tip

For any session other than its holder's, a handoff in a default-branch slot SHALL be stale when its checkpoint differs from the default branch's remote-tracking tip already on disk, unless the checkpoint is the local HEAD and the local branch is ahead of that tip. A deliberate handoff written with no resolvable session id SHALL warn, and a slot refusal SHALL name the holder's writer-lease state when it is known.

#### Scenario: Checkpoint behind origin does not hold the slot

- **WHEN** `claude@main` holds a handoff at checkpoint `A`, local `main` is at `A`, and `origin/main` is at a later commit `B`
- **THEN** the handoff is stale with reason `origin/main moved from A -> B` and a new handoff from another session is written

#### Scenario: Unpushed local main keeps its handoff fresh

- **WHEN** the handoff's checkpoint is local `main`'s HEAD and local `main` is ahead of `origin/main`
- **THEN** the handoff is fresh and still refuses another session's write

#### Scenario: Holder's own session keeps its handoff across compaction

- **WHEN** the holder's session compacts or starts again with local `main` unpulled and `origin/main` ahead of the checkpoint
- **THEN** the handoff keeps its five fields and is shown at session start, while another session can still replace it

#### Scenario: Handoff without a session id warns

- **WHEN** a deliberate handoff is written and no session id resolves
- **THEN** the writer is told the handoff will hold its slot against every session

#### Scenario: Refusal names the holder's writer lease

- **WHEN** a handoff is refused because another session's fresh handoff holds the slot and the writer lease belongs to that session
- **THEN** the refusal says whether that lease is live, with its pid, or exited; it says nothing about a lease it cannot attribute

#### Scenario: An Antigravity tool shell supplies its session id

- **WHEN** a deliberate handoff is written from a shell whose environment sets `ANTIGRAVITY_CONVERSATION_ID` and no `ATEAM_SESSION_ID`, `CLAUDE_SESSION_ID`, `CLAUDE_CODE_SESSION_ID`, `CODEX_SESSION_ID` or `GEMINI_SESSION_ID`
- **THEN** the handoff records that value as its session id and no `without a session id` warning is printed
- **AND** when `ATEAM_SESSION_ID` is also set, its value is the session id

### Requirement: Prune finished worktrees the caller owns

`ateam state prune [--dry-run] [--agent <name>] [--force]` SHALL remove a linked worktree, its local branch, and its remote branch only when the caller's agent owns the worktree, its tree is clean, the refreshed state labels it finished, and, unless `--force` is passed, no other session occupies it. It SHALL list every other linked worktree with its keep reason, print a warning when forge sync fell back to the cache, and mark prune candidates in pickup.

#### Scenario: A finished, clean, owned worktree is removed

- **WHEN** `claude` runs `ateam state prune` and a linked worktree on `claude/<topic>` is clean and labelled `merged via #<n>` or `merged (ancestor of main)`
- **THEN** the worktree is removed only if its live branch and head still match the refreshed state, the local branch is deleted only while it points at that head, the remote branch is deleted only under a lease on that head (`--force-with-lease`), and one `removed <branch>: <label>` line is printed
- **AND** a worktree whose head or branch moved since the refresh is kept as `moved since refresh`, a local or remote branch that moved before its deletion is kept and named, and a branch deletion that fails without the branch having moved is reported as `failed` with git's error

#### Scenario: Unsafe or foreign worktrees are kept

- **WHEN** a linked worktree is dirty, has an unknown dirty state, is labelled `ahead of merged`, `open PR`, `no PR`, `PR unknown (cache predates branch)`, or `no commits yet`, is on another agent's prefix or no agent prefix, is the current checkout, or is on the default branch
- **THEN** it is listed as `kept <branch>: <reason>` and nothing about it changes
- **AND** a worktree on a branch with no agent prefix is kept as `no agent prefix (host-created branch)`
- **AND** the main working tree (the first `git worktree list` entry) is kept as `main working tree`, whatever its branch

#### Scenario: A detached review checkout of a closed PR is removed

- **WHEN** a detached linked worktree's directory is named `<agent>-review-pr-<n>[-<suffix>]` for the caller's agent, no cached PR `<n>` on any forge is open, and its head equals the head of a closed or merged cached PR `<n>`
- **THEN** the checkout is pinned to a temporary branch, removed, and the pin deleted only while it still points at that head, so a commit landing during removal stays on the pin
- **AND** if any cached PR `<n>` is open, or no closed PR `<n>` has that head, the worktree is kept
- **AND** without `--force`, a checkout another session occupies is kept under the same lease and handoff rules as a finished branch worktree

#### Scenario: Dry run and pickup hint

- **WHEN** `--dry-run` is passed
- **THEN** the same lines are printed with `would remove` in place of `removed`, and no worktree, branch, or remote ref changes
- **AND WHEN** pickup renders a worktree the same check would remove for the current agent, its line ends with `, prune candidate)`

#### Scenario: A finished worktree another session occupies is kept

- **WHEN** a finished, clean, owned branch worktree's own `.ateam/writer.json` names a session other than the caller's whose pid is alive or whose `last_seen` is within the writer-lease TTL, or its own `.ateam/state.json` holds a handoff for its branch from a session other than the caller's written less than 30 minutes ago
- **THEN** it is kept as `session <id> holds the lease (<age> ago)` or `session <id> handed off <age> ago; prune after 30m or pass --force`, and pickup does not mark it a prune candidate
- **AND** a lease or handoff from the caller's own session does not keep it, while with no resolvable caller session every lease and handoff does
- **AND** a writer lease or `.ateam/state.json` that exists but cannot be read or parsed keeps it as `writer lease unreadable: <err>` or `handoff cache unreadable: <err>`, while a missing one keeps nothing
- **AND WHEN** `--force` is passed, the worktree is removed as if neither rule applied (with `--dry-run`, listed as `would remove`), and every other keep reason still holds

#### Scenario: Pickup names the owner of a host-created branch

- **WHEN** pickup renders a linked worktree whose branch has no agent prefix (a host such as T3 Code created it on `t3/<topic>`)
- **THEN** its line names the agent from that worktree's handoff slot for the branch, else from its writer lease, else `owner unknown`

#### Scenario: The coordinator worktree is kept

- **WHEN** a clean linked worktree on the caller's `<agent>/coordinator` branch is labelled `merged (ancestor of main)` or `merged via #<n>`
- **THEN** without `--force` it is listed as `kept <agent>/coordinator: coordinator worktree; pass --force once the run has ended`, and pickup does not mark it a prune candidate
- **AND WHEN** `--force` is passed, it is removed under the same checks as any finished worktree (with `--dry-run`, listed as `would remove`)


#### Scenario: An Antigravity tool shell resolves the caller as agy

- **WHEN** `ateam state prune` runs with no `--agent` from a shell whose environment sets `ANTIGRAVITY_AGENT` to a non-empty value and neither `ATEAM_AGENT` nor a Claude, Codex or Gemini host variable (`CLAUDECODE`, `CLAUDE_SESSION_ID`, `CODEX_SESSION_ID`, `GEMINI_SESSION_ID`)
- **THEN** the caller is `agy`, so a finished, clean `agy/<topic>` worktree is removed (with `--dry-run`, listed as `would remove`) and a `gemini/<topic>` worktree is kept as `owned by gemini`
- **AND** when `ATEAM_AGENT` is also set, its value is the caller
