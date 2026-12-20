# model-review

## MODIFIED Requirements

### Requirement: Review request spec
`ateam review request <pr>` SHALL print one JSON object naming the PR, its head sha, the reviewer's prompt (`$review-pr <n>` for codex, else `/review-pr <n>`), the implementer runs, the eligible reviewer runs, the detected host, `return_to`, and a `launch` field of `manual`, `printed`, or `executed`. It SHALL execute a host manifest `launch` command only when `review_launch` is `agent`, as an argument array without a shell.

#### Scenario: Eligible runs
- **WHEN** the policy ranks the implementers
- **THEN** `eligible` lists each model whose tier is not below every implementer's, from another provider when `cross_provider` is set, at the highest implementer band
- **AND** when the required effort band is `low` and the provider's low band lists `low` alongside `none` or `minimal`, candidate selection uses `low`

#### Scenario: Frontier implementer under cross-provider
- **WHEN** the PR body says `implemented-by: claude (opus, high)` and the policy sets `cross_provider: true`
- **THEN** `eligible` lists only frontier models of codex and gemini at the `high` band

#### Scenario: Manual never executes
- **WHEN** `review_launch` is `manual` and a manifest with `launch` exists
- **THEN** the object is printed with `launch: manual` and no command runs

#### Scenario: Agent executes the manifest
- **WHEN** `review_launch` is `agent` and the detected host's manifest has `launch`
- **THEN** the expanded argument array runs without a shell and the object says `launch: executed`

#### Scenario: Offline without implementers
- **WHEN** no `--implementer` flag is given and the PR body cannot be fetched
- **THEN** the command exits 2 naming the flag

#### Scenario: Reviewer the gate would reject
- **WHEN** a host manifest exists and the `--reviewer` run, or the first eligible run when none is given, shares an implementer's provider under `cross_provider`, fails the comparison against an implementer, or does not exist
- **THEN** the command exits 2 with the reason, runs no command and prints no tool text

#### Scenario: Launch without a way back
- **WHEN** a host manifest's `launch` tool or command names `{return_to}` and neither `--return-to` nor the host's environment supplies one
- **THEN** the command exits 2 naming `--return-to`, runs no command and prints no tool text
- **AND** with `--dry-run` it prints the same line as a warning and exits 0

#### Scenario: Head from the PR
- **WHEN** `--implementer` is given and the command runs from a checkout whose `HEAD` is not the PR's head
- **THEN** `head_sha` is the PR's head read from the forge
- **AND** when the PR cannot be read the command exits 2 naming its head and prints nothing

#### Scenario: Prompt follows the reviewer's agent
- **WHEN** the `--reviewer` run, or the first eligible run when none is given, is codex
- **THEN** `prompt` and every expanded `{prompt}` are `$review-pr <n>`
- **AND** for a claude or gemini reviewer, or when no run is eligible, they are `/review-pr <n>`

#### Scenario: Repository a forge list names
- **WHEN** a forge list is committed, or with none committed an earlier release's board saved one in `.ateam/state.json`, and the entry active for state is a Gitea one
- **THEN** the PR is read at that entry's address, owner and repository, wherever origin or `GITEA_URL` points, and no other server gets a request
- **AND** with no list it is read where forge detection resolves, and on GitHub through `gh`, which picks the repository itself
- **AND** a forge only remembered from an earlier sync, or a copy of a removed committed list, is not a list

#### Scenario: Private Gitea repository
- **WHEN** the PR is read from a Gitea and a read token is set
- **THEN** the read sends the token `ateam review gate` would send, with or without `--implementer`, follows no redirect, and the token is in no output, error, launch command or stored request
- **AND** with no token set the read is anonymous

#### Scenario: Forge choice that cannot be read
- **WHEN** `.agents/ateam.json` is invalid or `.ateam/state.json` cannot be opened
- **THEN** the command exits 2 naming the cause and contacts no server
- **AND** a state file that does not parse is recovered as everywhere else, and the request goes on as with no saved list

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
- **WHEN** the requested PR holds three `REQUEST CHANGES` records and no continue line, and the cache has no card for it or was cleared by a change of repository whose sync failed
- **THEN** the command exits 2 naming `review-rounds-continue: 3`
- **AND** it does so in a fork checkout whose `upstream` is the PR's repository, with no origin, after a GitHub repository rename whether the checkout names the old or the new name, and when the settings and the request reach one Gitea server by two addresses
- **AND** with a cache that cannot be opened the request stops before it reads the PR, as *Forge choice that cannot be read* says
