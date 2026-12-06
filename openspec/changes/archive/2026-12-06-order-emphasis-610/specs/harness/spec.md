## MODIFIED Requirements

### Requirement: Shared computed next issue

`ateam state next` SHALL name the first issue in the earliest open milestone's `Order:` line that is open, has no open `Depends on:` issue, carries neither `status:needs-decision` nor `status:blocked`, and is not claimed by an open PR, printing why each earlier issue was skipped. It SHALL name nothing, with a reason, when that milestone, a milestone it waits on, or the dependencies cannot be determined, and never an issue no `Order:` line places. Pickup SHALL show `next=` from the cache.

#### Scenario: Claimed and dependent issues are skipped

- **WHEN** the earliest milestone's description reads `Order: #1 -> #2 -> #3`, an open PR body says `Closes #1`, and #2 has a comment `Depends on: #1`
- **THEN** `ateam state next` names #3, with #1 skipped as claimed and #2 skipped as waiting on #1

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
