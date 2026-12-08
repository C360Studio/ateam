## MODIFIED Requirements

### Requirement: BLOCKED caveat comes only from a Hold line
`ateam state spec-queue` SHALL report an open task as `BLOCKED` only through a `Hold:` line whose leading token is not `HALT`, `RED`, or `OPEN-Q`. The words `blocked`, `blocking`, or `hold` in a task's own text SHALL add no caveat. A task's own text SHALL raise `RED` only through the case-sensitive word `RED`; the words `red`, `failed`, or `failing` SHALL add no caveat. The `HALT`, `WONTDO`, and `OPEN-Q` word rules SHALL stay unchanged.

#### Scenario: Prose mention of blocked
- **WHEN** an open task's first line reads `- [ ] 2.1 Unblock the queue when #12 is no longer blocked`
- **THEN** spec-queue reports no caveat for that task

#### Scenario: Hold line still blocks
- **WHEN** an open task carries `Hold: waiting on #12`
- **THEN** spec-queue reports one `BLOCKED` caveat for that task

#### Scenario: Prose describing failure handling
- **WHEN** an open task's first line reads `- [ ] 2.1 A missing head object or failed read sets GateFilesUnknown`
- **THEN** spec-queue reports no caveat for that task

#### Scenario: RED marker still flags
- **WHEN** an open task's first line reads `- [ ] 1.5 RED — integration suite is failing on port check`, or an open task carries `Hold: RED: main CI is failing`
- **THEN** spec-queue reports one `RED` caveat for that task
