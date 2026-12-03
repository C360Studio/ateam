## ADDED Requirements

### Requirement: Default-branch checkout writes no writer lease
`ateam hook` SHALL NOT write or refresh the writer lease on `session-start`, `before-prompt`, or `turn-end` while the checkout is on the default branch (`default_branch` from `.agents/ateam.json`, else `main` or `master`), and SHALL otherwise behave as for any session. A checkout on any other branch, or detached, SHALL keep today's lease behavior.

#### Scenario: Session starts in the main checkout and moves to its worktree
- **WHEN** a session runs session-start, before-prompt, and turn-end in a checkout on `main`, then before-prompt in a linked worktree on `claude/topic`
- **THEN** the main checkout has no `.ateam/writer.json` written by that session, and the worktree's lease names the session

#### Scenario: Existing lease on the default branch is left alone
- **WHEN** a default-branch checkout already holds a writer lease and a session runs the three events there
- **THEN** the lease file is byte-for-byte unchanged

#### Scenario: Feature branch and detached checkout
- **WHEN** a session runs session-start on a feature branch or a detached checkout with no competing writer
- **THEN** it writes the writer lease as before

### Requirement: BLOCKED caveat comes only from a Hold line
`ateam state spec-queue` SHALL report an open task as `BLOCKED` only through a `Hold:` line whose leading token is not `HALT`, `RED`, or `OPEN-Q`. The words `blocked`, `blocking`, or `hold` in a task's own text SHALL add no caveat. The `HALT`, `RED`, `WONTDO`, and `OPEN-Q` word rules SHALL stay unchanged.

#### Scenario: Prose mention of blocked
- **WHEN** an open task's first line reads `- [ ] 2.1 Unblock the queue when #12 is no longer blocked`
- **THEN** spec-queue reports no caveat for that task

#### Scenario: Hold line still blocks
- **WHEN** an open task carries `Hold: waiting on #12`
- **THEN** spec-queue reports one `BLOCKED` caveat for that task
