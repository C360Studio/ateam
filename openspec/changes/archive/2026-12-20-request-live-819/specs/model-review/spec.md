## MODIFIED Requirements

### Requirement: Re-review to the reviewing session
`ateam review request --reviewer-session <id> <pr>` SHALL send the fixed re-review text to `<id>` through the host manifest's `notify` action only when the newest review record among the PR's comments, read from the forge by that request, is `REQUEST CHANGES` or `APPROVE` at a sha other than the PR head and its reviewer run passes the gate comparison against the current implementers; otherwise, or with `--fresh`, it SHALL print the fresh launch spec naming why.

#### Scenario: Same reviewer after changes requested
- **WHEN** the newest record on the PR is `REQUEST CHANGES` at an older sha and its run still passes the comparison
- **THEN** the re-review text naming the record sha and the head is sent to the reviewer session and no launch runs

#### Scenario: Same reviewer after an approved PR moved
- **WHEN** the newest record on the PR is `APPROVE` at an older sha, as after a catch-up merge of `main` touching the PR's files, and its run still passes the comparison
- **THEN** the re-review text naming `APPROVE`, the record sha and the head is sent to the reviewer session and no launch runs

#### Scenario: Fresh launch instead
- **WHEN** the record has neither verdict, is at the head, is absent, names a run the gate now rejects, or `--fresh` is given
- **THEN** the fresh launch spec is printed with `rereview` naming the reason and nothing is sent to the reviewer session

#### Scenario: Reviewer unreachable
- **WHEN** the manifest's `notify` command fails for the reviewer session
- **THEN** the fresh launch spec is printed with `rereview: unreachable`

### Requirement: Owner decision after the third rejecting review
`ateam review request <pr>` SHALL exit 2, launching nothing and sending nothing to a reviewer session, when the PR's comments, read by that request, hold three or more review records with `Verdict: REQUEST CHANGES` on the PR and the newest unfenced `review-rounds-continue: <n>` comment line does not name that count. Its stderr SHALL name the line to post, offer an outside design read by an architect run, and list each rejecting round's reviewed sha and reviewer run.

#### Scenario: Third rejection stops the next round
- **WHEN** the PR holds three `REQUEST CHANGES` records for the PR and no continue line
- **THEN** the command exits 2, runs no command, prints no tool text, and stderr names `review-rounds-continue: 3`

#### Scenario: Third rejection offers an outside design read
- **WHEN** the PR holds three `REQUEST CHANGES` records for the PR and no continue line
- **THEN** stderr names an outside design read by an architect run before the continue line

#### Scenario: Two rejections pass
- **WHEN** the PR holds two `REQUEST CHANGES` records
- **THEN** the request proceeds as before

#### Scenario: The decision lifts one round
- **WHEN** the PR holds three `REQUEST CHANGES` records and a comment line `review-rounds-continue: 3`
- **THEN** the request proceeds
- **AND** after a fourth `REQUEST CHANGES` record with only that line, the command exits 2 naming `review-rounds-continue: 4`

#### Scenario: Same-session re-review stops too
- **WHEN** `--reviewer-session` is given and the stop applies
- **THEN** nothing is sent to the reviewer session and the command exits 2

#### Scenario: Fenced line ignored
- **WHEN** the only continue line sits inside a code fence
- **THEN** it does not lift the stop

#### Scenario: An unread comments page keeps the rejections
- **WHEN** the PR holds three `REQUEST CHANGES` records and the request's read of its comments fails, answers something other than a list, or on Gitea holds a different number of comments than `X-Total-Count` names
- **THEN** the command exits 2 naming the reason, runs no command, prints no launch spec, and uses no cached record in its place
- **AND** it does the same when the PR's number of records is not known, with or without a cached card

#### Scenario: Another repository's pull request of the same number
- **WHEN** `.ateam/state.json` holds a PR of the requested number with three `REQUEST CHANGES` records from another repository, after the origin or the committed settings changed or while the two name different repositories, and the requested PR holds none
- **THEN** the request proceeds, and its re-review uses no record of the other PR
- **AND** the same holds when the local state scan fails

#### Scenario: The stop does not depend on the cache
- **WHEN** the requested PR holds three `REQUEST CHANGES` records and no continue line, and the cache has no card for it, cannot be opened, or was cleared by a change of repository whose sync failed
- **THEN** the command exits 2 naming `review-rounds-continue: 3`
- **AND** it does so in a fork checkout whose `upstream` is the PR's repository, with no origin, after a GitHub repository rename whether the checkout names the old or the new name, and when the settings and the request reach one Gitea server by two addresses
