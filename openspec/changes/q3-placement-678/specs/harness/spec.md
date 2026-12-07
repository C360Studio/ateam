## MODIFIED Requirements

### Requirement: Recorded decision lines

An issue's recorded decision SHALL be the first matching line of its newest comment that has one, else of its body, else a label starting `decision:`, skipping placement records, else the newest one. After trimming whitespace and leading `*` or `_`, a line SHALL match when it starts, ignoring case, with `Decision:` or `Ruling:`, or with `Owner decision` or `Owner ruling` and contains a `YYYY-MM-DD` date. Q3 SHALL NOT report a placement record. Queue-check and the session summary SHALL read it.

#### Scenario: A dated owner ruling is recorded

- **WHEN** an issue's newest comment has the line `**Owner ruling (2026-10-30):** keep the cap`
- **THEN** that line is the issue's recorded decision

#### Scenario: An undated owner phrase is not a decision

- **WHEN** a `status:needs-decision` issue's body has the line `Owner decision needed: pick A or B` and no comment has a matching line
- **THEN** the issue has no recorded decision and `ateam state queue-check` does not report it as decided

#### Scenario: The existing prefixes still match

- **WHEN** an issue comment has the line `Decision: use Gitea v1 issues`
- **THEN** that line is the issue's recorded decision

#### Scenario: A placement record is recorded but does not resolve Q3

- **WHEN** a `status:needs-decision` issue in milestone `v0.4.17 Cleanup` has only the comment line `Owner decision 2026-12-03 (recorded by claude on the owner's approval): placed in v0.4.17 Cleanup.`
- **THEN** that line is the issue's recorded decision and the session-start summary lists it
- **AND** `ateam state queue-check` does not report the issue as decided
- **AND** a line is a placement record when its text after its first `:`, trimmed of whitespace, `*` and `_`, starts, ignoring case, with `placed in`, `placed on`, `placed at` or `scheduled in`, and it contains the first word of the issue's milestone title as a whole word

#### Scenario: A substantive ruling wins over a newer placement

- **WHEN** an issue's newest comment is a placement record and an older comment, or a later line of the same comment, has `Ruling: keep the cap`, and every line of each comment is scanned
- **THEN** `Ruling: keep the cap` is the issue's recorded decision and `ateam state queue-check` reports a `status:needs-decision` issue as decided

#### Scenario: A ruling on the placement line wins

- **WHEN** a `status:needs-decision` issue in milestone `v0.4.17 Cleanup` has only the comment line `Owner decision 2026-12-07: placed in v0.4.17 Cleanup. Ruling: keep the cap.`
- **THEN** `Ruling: keep the cap.` is the issue's recorded decision and `ateam state queue-check` reports the issue as decided
- **AND** a placement record carrying `Decision:` or `Ruling:` after its first `:` is classified on its full text and recorded from that marker

#### Scenario: A placement word without the issue's milestone is a ruling

- **WHEN** an issue in milestone `v0.4.17 Cleanup` has the comment line `Ruling: placed on hold until the gate lands`
- **THEN** that line is a substantive recorded decision
