## ADDED Requirements

### Requirement: Outstanding review request in pickup
`ateam review request` SHALL record each request it hands to a host (launch `printed` or `executed`, or a same-session re-review) in the requester's `.ateam/state.json`, one entry per forge and PR, and nothing otherwise. Pickup and session-start SHALL print one `Review requests:` block with the newest request per forge and PR from local worktree caches, with no network call and no local PR worktree needed, until a cached record names its sha or its cached card is done.

#### Scenario: Request outlives its requester
- **WHEN** a coordinator's checkout recorded a printed launch for GitHub PR 12 at `abc1234` by `codex (gpt-6-astra, medium)` and its session has exited
- **THEN** pickup from any local checkout prints, under `Review requests:`, `github #12 at abc1234, codex (gpt-6-astra, medium), <age> ago from claude/coordinator, launch printed`

#### Scenario: No local worktree and no cached card
- **WHEN** the recorded PR has no local worktree and no sync cached its card
- **THEN** the request is still listed

#### Scenario: Record lands or PR closes
- **WHEN** the cached card for PR 12 holds a review record at the request's sha, or the card is done
- **THEN** pickup lists no request for PR 12, and prints no `Review requests:` block when none remain

#### Scenario: Nothing handed to a host
- **WHEN** `ateam review request` runs with `--dry-run`, under `review_launch: manual`, or its launch command fails
- **THEN** no request is recorded and pickup is byte-for-byte unchanged

#### Scenario: Cache write fails after a launch
- **WHEN** the launch command succeeded and the state write fails
- **THEN** stderr names the failure, the launch spec is printed, and the exit code is 0
