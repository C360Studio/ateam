## ADDED Requirements

### Requirement: Coordinator host capacity

The shipped `coordinate` skill SHALL, before starting any developer, judge or reviewer run, check its live sessions against a session cap, its live reviewers against a lower reviewer cap, and free disk against a floor, and SHALL hold a launch at a limit rather than drop it or stop a running session. Defaults SHALL derive from the machine and be overridable only per machine. It SHALL close a finished judge or reviewer terminal, never a developer session.

#### Scenario: A launch at a limit is held and named

- **WHEN** the coordinator would start a run while its live sessions are at the cap, or a reviewer while its live reviewers are at the reviewer cap, or while free disk is under the floor
- **THEN** the shipped skill holds that launch, names it and the limit it met in the next owner message, retries it at the next wake-up, and stops no running session

#### Scenario: Overrides are per machine

- **WHEN** `ATEAM_MAX_SESSIONS`, `ATEAM_MAX_REVIEWERS` or `ATEAM_MIN_FREE_GIB` is set to a positive integer in the coordinator's environment
- **THEN** the shipped skill uses it in place of the machine-derived default (sessions: CPU cores; reviewers: a quarter of the cores, at least one; floor: 10 GiB), ignores any other value, and no committed file sets these limits

#### Scenario: Finished helpers are closed

- **WHEN** a judge's ruling or a reviewer's record has been posted, its wake-up has arrived and its terminal is idle
- **THEN** the shipped skill ends and removes that terminal, and never ends or removes a developer session
