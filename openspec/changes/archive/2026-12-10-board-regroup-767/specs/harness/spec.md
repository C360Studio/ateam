## ADDED Requirements

### Requirement: Board status bar and tabs

The board SHALL open on a Needs you tab beside Work, Specs (the OpenSpec tab) and Harness, under an always-visible status bar whose counts of owner gates and of cards in progress, in review and blocked ignore the Work filters and each select their tab. Tabs SHALL follow the WAI-ARIA tabs pattern. Session context SHALL open in the side drawer from Running now, the Current Ops list. Every fact shown before SHALL stay reachable, with no API route or payload field added.

#### Scenario: Opens on Needs you with counts

- **WHEN** the board loads a state with one `status:needs-decision` issue, two cards in progress and none in review or blocked, while the Work filter text matches no card
- **THEN** Needs you is the selected tab and lists the gate, and the status bar reads 1 need you, 2 in progress, 0 in review and 0 blocked
- **AND** choosing the in-progress count selects Work and moves focus to its tab

#### Scenario: Panels by tab

- **WHEN** the board has loaded
- **THEN** the status bar holds the repository switcher, the four counts, the age of the last forge sync (`not synced` when none), a sync control per configured forge and settings
- **AND** Needs you holds the owner gates, judge rulings and Running now; Work the board columns, a Board/Table toggle, filters and card creation; Specs the in-flight changes, queue and holds, with the requirements collapsed; Harness the subscription usage, model routing, per-worktree tokens and the shortcut inventory

#### Scenario: Tabs from the keyboard

- **WHEN** focus is on the selected tab and the user presses ArrowRight, End, then ArrowRight
- **THEN** Work, then Harness, then Needs you is selected and focused, and only the selected tab is in the Tab order

#### Scenario: Proposal awaiting approval without opening Specs

- **WHEN** a worktree holds a change with `Hold: OPEN-Q proposal awaits owner approval` and the user has not opened Specs
- **THEN** Needs you lists the proposal with its digest

#### Scenario: Session context in the drawer

- **WHEN** the user chooses Details on a Running now row whose worktree has a handoff
- **THEN** the side drawer shows that worktree's writer status, prune verdict, tokens and the handoff inside the region labelled agent-written, and no session context is shown outside the drawer
- **AND** closing the drawer returns focus to that row's Details button
- **AND** a card's linked-worktree action opens the same session in the drawer, and closing it returns focus to that action when it is still shown

#### Scenario: Done collapsed

- **WHEN** Work opens on a state holding done cards
- **THEN** neither the board nor the table shows them, and a `Show done (N)` control with their count shows them when chosen

#### Scenario: Narrow window

- **WHEN** the window is 760px wide
- **THEN** the board columns stack in one column, a column with no cards shows only its header, and the page does not scroll sideways

## MODIFIED Requirements

### Requirement: Read-only owner gates and judge rulings on the board

The board SHALL show, on the Needs you tab above Running now, each owner gate it can derive from the forge cache and each worktree's sessions and OpenSpec changes, with a link: a proposal awaiting approval with its digest, a developer question, a gate-file approval owed at a pull request's live head, an issue labelled `status:needs-decision` or `status:blocked`, and a pull request at its review-round limit. It SHALL list the newest judge rulings the last sync read, and SHALL change no state.

#### Scenario: Each gate kind is listed

- **WHEN** one worktree holds a change with `Hold: OPEN-Q proposal awaits owner approval`, another a handoff whose goal opens with `question`, an open pull request's branch changes `Taskfile.yml` with its newest approval naming an older head, an issue carries `status:needs-decision`, and a pull request has three REQUEST CHANGES records and no continue line
- **THEN** the panel lists five gates, the proposal with its digest, each linking its pull request or issue
- **AND** a pull request with the label on whose newest comment begins `gate-change-approved:` and an abbreviated or uppercase prefix of its live head, or one with two rejections, or three and `review-rounds-continue: 3`, is not listed
- **AND** an approval written on a later line of an ordinary comment, or a missing label, leaves the gate-file pull request listed

#### Scenario: Gate files follow the forge head

- **WHEN** a pull request renames `Taskfile.yml` to a path outside the gate list, and another's local worktree holds an unpushed commit changing `Taskfile.yml` that its forge head lacks
- **THEN** the first is listed as changing a gate file, and the second is not
- **AND** when the forge head is missing locally, the merge base cannot be found or the gate-files script cannot be read, its row says gate files were not checked
- **AND** handoff text appears only inside a region labelled agent-written

#### Scenario: Rulings and the empty state

- **WHEN** a synced comment opens with `Question:` and carries a `Ruling:` line, and another carries a `Ruling:` line alone
- **THEN** the rulings list shows the first with its item and link, and not the second
- **AND** with no gate the panel reads `Nothing is waiting on you.`, and it holds no button or form
- **AND** in a repository without `scripts/gate-files.sh` the panel says gate files were not checked
