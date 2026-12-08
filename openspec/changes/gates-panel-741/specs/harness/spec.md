## ADDED Requirements

### Requirement: Read-only owner gates and judge rulings on the board

The board SHALL show, below Current Ops, each owner gate it can derive from the forge cache and each worktree's sessions and OpenSpec changes, with a link: a proposal awaiting approval with its digest, a developer question, a gate-file approval owed at a pull request's live head, an issue labelled `status:needs-decision` or `status:blocked`, and a pull request at its review-round limit. It SHALL list the newest judge rulings the last sync read, and SHALL change no state.

#### Scenario: Each gate kind is listed

- **WHEN** one worktree holds a change with `Hold: OPEN-Q proposal awaits owner approval`, another a handoff whose goal opens with `question`, an open pull request's branch changes `Taskfile.yml` with its newest approval naming an older head, an issue carries `status:needs-decision`, and a pull request has three REQUEST CHANGES records and no continue line
- **THEN** the panel lists five gates, the proposal with its digest, each linking its pull request or issue
- **AND** a pull request approved at its live head with the label on, or one with two rejections, or three and `review-rounds-continue: 3`, is not listed
- **AND** handoff text appears only inside a region labelled agent-written

#### Scenario: Rulings and the empty state

- **WHEN** a synced comment opens with `Question:` and carries a `Ruling:` line, and another carries a `Ruling:` line alone
- **THEN** the rulings list shows the first with its item and link, and not the second
- **AND** with no gate the panel reads `Nothing is waiting on you.`, and it holds no button or form
- **AND** in a repository without `scripts/gate-files.sh` the panel says gate files were not checked
