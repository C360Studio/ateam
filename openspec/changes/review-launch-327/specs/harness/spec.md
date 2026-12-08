## ADDED Requirements

### Requirement: Outstanding review request in pickup
`ateam review request` SHALL record each request it hands to a host (a launch `printed` or `executed`, or a same-session re-review) in the requesting checkout's `.ateam/state.json`, one entry per forge and PR naming the head sha, reviewer run, requester branch and time, and SHALL record nothing otherwise. Pickup and session-start SHALL print the newest request for each worktree's open PR from local worktree caches, with no network call, until a cached review record names its sha.

#### Scenario: Request outlives its requester
- **WHEN** a coordinator's checkout recorded a printed launch for PR 12 at `abc1234` by `codex (gpt-6-astra, medium)` and its session has exited
- **THEN** pickup from any local checkout prints `review requested: at abc1234, codex (gpt-6-astra, medium), <age> ago from claude/coordinator, launch printed` under PR 12's worktree line

#### Scenario: Record lands
- **WHEN** the cache holds a review record for PR 12 whose sha is the request's sha, or PR 12's card is done
- **THEN** pickup prints no request line for PR 12

#### Scenario: Head moved past the request
- **WHEN** the worktree head is not the request's sha and no record names that sha
- **THEN** the request line ends with `, head moved`

#### Scenario: Nothing handed to a host
- **WHEN** `ateam review request` runs with `--dry-run`, under `review_launch: manual`, or its launch command fails
- **THEN** no request is recorded and pickup is byte-for-byte unchanged

#### Scenario: Cache write fails after a launch
- **WHEN** the launch command succeeded and the state write fails
- **THEN** stderr names the failure, the launch spec is printed, and the exit code is 0
