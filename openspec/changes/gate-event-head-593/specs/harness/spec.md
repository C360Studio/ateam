# Delta: harness

## ADDED Requirements

### Requirement: Gate verdicts are bound to the event head

When given the head commit of the event that started it, `scripts/gate-files.sh` and `ateam review gate` (the probe and the merge check) SHALL judge a pull request only while its live head equals that commit, rereading on the gate retry waits while it differs and then exiting 2 naming both commits, never passing on another head's file list. Both forges' gate workflows SHALL pass `github.event.pull_request.head.sha`.

#### Scenario: A forge that lags the push catches up

- **WHEN** the event head is H and the first pull request read reports an older head, the next reports H
- **THEN** the check reaches the verdict it reaches for H with no lag

#### Scenario: A forge that never shows the event head

- **WHEN** the event head is H and every pull request read reports another head
- **THEN** `Gate files`, the probe and `Merge check` exit 2 naming H and the live head, never printing that the pull request touches no gate file or is documents only

#### Scenario: A hand run without a head

- **WHEN** `scripts/gate-files.sh <pr>` runs with no head argument
- **THEN** it judges the live head and its verdict line names that head
