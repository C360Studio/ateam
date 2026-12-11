## MODIFIED Requirements

### Requirement: Shared computed next issue

`ateam state next` SHALL name the first issue in the earliest open milestone's `Order:` line that is open, has no open `Depends on:` issue, carries neither `status:needs-decision` nor `status:blocked`, and is not claimed by an open PR, printing why each earlier issue was skipped. It SHALL name nothing, with a reason, when that milestone, a milestone it waits on, or the dependencies cannot be determined, and never an issue no `Order:` line places. Pickup SHALL show `next=` from the cache.

#### Scenario: Claimed and dependent issues are skipped

- **WHEN** the earliest milestone's description reads `Order: #1 -> #2 -> #3`, an open PR body says `Closes #1`, and #2 has a comment `Depends on: #1`
- **THEN** `ateam state next` names #3, with #1 skipped as claimed and #2 skipped as waiting on #1

#### Scenario: Claims by URL, by repository, and on an epic-labelled PR

- **WHEN** the earliest milestone's description reads `Order: #1 -> #2 -> #3 -> #4`, one open PR labelled `type:epic` says `Closes #1`, another says `Closes https://github.com/o/r/issues/2` from repository `o/r`, and a third says `Fixes other/repo#3`
- **THEN** #1 and #2 are skipped as claimed, since a URL claims only when its host and `<owner>/<repo>` are the PR's own and `<owner>/<repo>#n` only on the PR's own host, #3 is named, and no PR is listed as an unplaced issue whatever its labels

#### Scenario: Milestone order follows After lines

- **WHEN** milestone B's description reads `After: A` and A has an open issue in its `Order:` line
- **THEN** the next issue comes from A, and none comes from B while A has an open ordered issue

#### Scenario: The order cannot be determined

- **WHEN** two open milestones with `Order:` lines both lack an `After:` line naming an open milestone
- **THEN** the pickup line shows `next=none (milestone order ambiguous)` and pickup exits 0

#### Scenario: Unplaced issues are listed, never named

- **WHEN** an open issue has no milestone, or is in a milestone but absent from its `Order:` line
- **THEN** `ateam state next` lists it as unplaced and never names it next

#### Scenario: Emphasised Order line

- **WHEN** milestone A's description reads `**Order:** #1 -> #2` and milestone B's reads `After: A` and `Order: #3`
- **THEN** `ateam state next` names #1 from A

#### Scenario: A lossy Order line is refused

- **WHEN** a milestone's description reads `Order: #1 > #2` or `Order: #1, #2 and #3`
- **THEN** the milestone is listed under `no order:` and none of its issues is named next

#### Scenario: A milestone waited on has no order

- **WHEN** milestone A has open issues and no readable `Order:` line, and milestone B's description reads `After: A` and `Order: #3`
- **THEN** `ateam state next` names nothing, with the reason `milestone has no order` and milestone A

#### Scenario: A quoted older order does not win

- **WHEN** a milestone's description reads `> Order: #1 -> #2` on one line and `Order: #2 -> #1` on a later line
- **THEN** `ateam state next` reads the order as #2, then #1

#### Scenario: An order quoted inside prose does not win

- **WHEN** a milestone's description starts with the line `Order: #3 -> #4 -> #5` and a later paragraph quotes `"Create it, Order: #3 -> #4, After: A."`
- **THEN** `ateam state next` reads the order as #3, #4, #5

#### Scenario: Two different orders are refused

- **WHEN** a milestone's description has two lines starting with `Order:`, one reading `#1 -> #2` and one `#2 -> #1`
- **THEN** the milestone is listed under `no order:` and none of its issues is named next
- **AND WHEN** both lines read `Order: #1 -> #2`, the order is #1, then #2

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

#### Scenario: Conflicting Order and After lines are findings

- **WHEN** open milestone B's description has the lines `Order: #1 -> #2` and `Order: #2 -> #1`, and open milestone C's has `After: A` followed by `After: line moved to A by claude`
- **THEN** `ateam state queue-check` reports B quoting both orders and C quoting both titles, counts both in `queue=`, and exits 0
- **AND** `ateam state next` still reads C as after A
