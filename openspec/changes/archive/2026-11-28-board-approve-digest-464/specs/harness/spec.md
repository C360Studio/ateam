## MODIFIED Requirements

### Requirement: Approve an OpenSpec change from the board

`ateam serve` SHALL accept `POST /api/openspec/approve` with a change, its branch (a valid git branch name) and the approval digest the board showed. It SHALL read the files at the branch head commit, refuse a digest that differs from theirs, and write the owner approval edit in one forge commit refused when `proposal.md`, `design.md` or `tasks.md` changed after that read, never to a local worktree or the default branch. The approver is the write token's login.

#### Scenario: Approve a change holding on OPEN-Q

- **WHEN** the owner approves a change whose `tasks.md` holds `Hold: OPEN-Q proposal awaits owner approval`
- **THEN** the branch gains the bound `Approved-by:` header for the read `proposal.md` and `design.md` and the hold is removed in the same commit

#### Scenario: Stale or unheld change

- **WHEN** `proposal.md`, `design.md` or `tasks.md` changed on the branch after it was read, or the change has no approval hold, or the branch is the default branch
- **THEN** the endpoint returns 409 for the stale file and 400 otherwise, and writes nothing

#### Scenario: Shown text differs from the branch head

- **WHEN** the request's digest differs from the digest of `proposal.md` and `design.md` read at the branch head, as when the worktree holds an unpushed edit or the branch moved since the worktree pulled
- **THEN** the endpoint returns 409 telling the owner to push or pull, refresh, then approve again, and writes nothing
- **AND** a request with no digest gets 400 before any forge call

#### Scenario: Branch that is not a git branch name

- **WHEN** the branch is `@` or `HEAD`, starts with `-`, holds `..`, `@{`, a space, a control character or any of `~ ^ : ? * [ \ #`, or has a slash-separated part that is empty, starts with `.`, or ends with `.` or `.lock`
- **THEN** the endpoint returns 400 before any forge call and writes nothing
