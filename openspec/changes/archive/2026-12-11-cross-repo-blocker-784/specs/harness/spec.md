## MODIFIED Requirements

### Requirement: Queue health checks

`ateam state queue-check` SHALL list, from the forge cache, each `status:blocked` issue whose `Depends on:` issues are all closed or that has none, each `status:needs-decision` issue with a recorded decision, each unplaced open issue, each milestone over `queue.max_milestone_issues` open issues, each open milestone with none, and each `After:` line naming no milestone at all. The pickup line SHALL show `queue=<n>`, or `queue=unavailable` without the data. No command SHALL fail on a finding.

#### Scenario: A blocker that has closed

- **WHEN** an open issue carries `status:blocked` and `Depends on: #5`, and #5 is not in the open set
- **THEN** `ateam state queue-check` reports the issue as blocked on a closed dependency and exits 0

#### Scenario: Unplaced issues are findings

- **WHEN** an open issue has no milestone, or is in a milestone whose `Order:` line omits it
- **THEN** it is reported as unplaced and counted in `queue=`

#### Scenario: An After: line naming no milestone

- **WHEN** open milestone B's description reads `After: Old title`, whether or not B holds open issues, and no milestone, open or closed, has that title in any case
- **THEN** `ateam state queue-check` reports B, quoting `Old title`, counts it in `queue=`, and exits 0
- **AND WHEN** the line names an open milestone in another case, or one with no open issues left, B is not reported for it

#### Scenario: An After: line naming a closed milestone

- **WHEN** open milestone B's description reads `After: A`, and the forge's milestone read lists A, in any case, as closed
- **THEN** `ateam state queue-check` does not report B for that line
- **AND** A is not reported as finished or overloaded, and `ateam state next` does not treat A as an open milestone

#### Scenario: Findings never fail a check

- **WHEN** the cache holds findings
- **THEN** `ateam state pickup` and `ateam doctor --check` exit 0, and doctor prints the count

#### Scenario: A blocker in another repository

- **WHEN** an open issue carries `status:blocked` and `Depends on: C360Studio/semengine#956`
- **THEN** `ateam state queue-check` does not report the issue as naming no blocker, since a `Depends on:` line names an issue as `#n` or `<owner>/<repo>#n`
- **AND** ateam does not read the other repository's issue
- **AND WHEN** the line reads `Depends on: #5, other/repo#9` or `Depends on: other/repo#9, #5` and #5 is not in the open set, the issue is not reported as blocked on closed issues
- **AND** a `<owner>/<repo>#n` entry never makes `ateam state next` wait, even when it names this repository

#### Scenario: A pasted issue link is not a blocker name

- **WHEN** an open issue carries `status:blocked` and its only dependency line is `Depends on: https://github.com/C360Studio/semengine/issues/956`
- **THEN** `ateam state queue-check` reports the issue as naming no blocker, as it did before `<owner>/<repo>#n` was read

#### Scenario: Where a blocker in another repository ends

- **WHEN** an open issue carries `status:blocked` and its line reads `Depends on: o/r#9x, #5` or `Depends on: #4, o/r#9.txt, #5`
- **THEN** the `<owner>/<repo>#n` entry ends at its digits, as `#5x` names #5, so the issue names a blocker in another repository and `ateam state queue-check` does not report it as naming no blocker
- **AND** the list ends at the text after those digits, so `#5` is not read and `ateam state next` does not wait on it, while `#4` before it is read

