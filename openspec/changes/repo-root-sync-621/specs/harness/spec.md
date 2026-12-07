## MODIFIED Requirements

### Requirement: Durable shared state and five-field handoff

State SHALL round-trip mode and the five handoff fields without inventing board cards, serialize concurrent updates without losing fields, preserve the exact bytes of a cache that fails to parse before recovering from it, and render pickup prompts deterministically. PR handoff comments and pickup decision summaries SHALL preserve the recorded handoff and forge decisions.

#### Scenario: Concurrent updates

- **WHEN** independent updates set mode and handoff
- **THEN** both values survive loading the cache

#### Scenario: Stale handoff invalidation on HEAD drift or closed PR

- **WHEN** a recorded handoff's checkpoint SHA no longer matches HEAD, its branch changed, or its subject PR (matched at the start of `goal` or by the handoff's `branch` when no open PR exists for that branch) is closed/merged on the active forge in a different session
- **THEN** the handoff is marked stale, pickup reports the staleness reason instead of injecting the outdated five-field goal as active work, and pre-compact does not re-save the stale handoff
- **AND** historical PR mentions in `addresses`, `done_when`, or mid-sentence in `goal`, or a fresh handoff written in the current session at the current `HEAD` and `branch`, do not mark the handoff stale

#### Scenario: A PR number from the other forge does not stale a handoff

- **WHEN** GitHub and Gitea are both configured and a handoff's subject PR number, or a PR on its branch, matches a closed or merged cached PR card of the forge that is not active
- **THEN** that card does not mark the handoff stale, pickup and prune keep its slot, and a different session's deliberate handoff into the slot is still refused
- **AND** the handoff's `PR #<n>` label names only a PR card of the active forge

#### Scenario: Worktree merge reconciliation and pickup worktree section

- **WHEN** state is refreshed or `BuildPickupSummary` renders a repository with worktrees
- **THEN** each worktree's `merged_into_main` field is set to `true` when a `done` PR card for its branch has `merged: true` and `head_sha` matching the worktree `head` (with `ahead == 0` ancestor check as fallback and `false` when new commits exist ahead of the merged PR or when an open PR exists), and `BuildPickupSummary` prints a `Worktrees:` section listing each worktree's branch, dirty status, ahead count, and PR status (`merged via #n` or `open PR #n`)

#### Scenario: Per-agent per-branch handoff slots and pickup rendering

- **WHEN** multiple agents or branches record handoffs via `ateam state handoff`, `ateam_state(action="handoff")`, `pre-compact`, or the HTTP API
- **THEN** `.ateam/state.json` stores each handoff in `handoffs["<agent>@<branch>"]` (with `agent` resolved from `--agent`/`agent`, `ATEAM_AGENT`, the active writer lease, or branch prefix) while keeping `last_handoff` aliased to the current session's `<agent>@<branch>` slot
- **AND** `BuildPickupSummary` drops stale entries from `handoffs` per entry, prints the current session's `<agent>@<branch>` handoff first (`Last Handoff:\n...` or `Last Handoff: none for <agent>@<branch>`), and prints one deterministic line per other live handoff (`other handoffs: <agent>@<branch> (<age>, PR #<n>)`)

#### Scenario: A deliberate handoff does not replace another session's fresh handoff

- **WHEN** `ateam state handoff`, `ateam_state(action="handoff")`, or the HTTP API records a handoff into a slot that holds a non-stale handoff which is not a pre-compact auto-save and belongs to a different or unknown session
- **THEN** the write is refused and the slot is unchanged, no PR comment is posted, and the refusal names the slot, the holding session, its goal and its age (CLI exit 2, MCP tool error, HTTP 409)
- **AND** `--force` (CLI), `force: true` (MCP), or `?force=1` (HTTP) replaces it

#### Scenario: Pickup shows handoffs recorded inside linked worktrees

- **WHEN** `BuildPickupSummary` renders a worktree other than the current checkout whose own `.ateam/state.json` holds a handoff for that worktree's branch (`HEAD` for a detached worktree) in a slot the current state does not hold
- **THEN** pickup prints `    handoff: <goal> (<agent>@<branch>, <age>)` under that worktree's line, adding `, stale` when the current state's staleness rules (saved flag, worktree head, closed or merged PR, same-session exception) find it stale
- **AND** a missing or unreadable worktree state prints nothing, and storage of handoffs is unchanged

#### Scenario: State help is read-only

- **WHEN** `ateam state --help`, `ateam state -h`, or `ateam state help` runs
- **THEN** it prints every `state` subcommand and exits 0 without reading or writing `.ateam/state.json`, touching the writer lease, syncing a forge, or posting a comment
- **AND** an unknown `state` subcommand still exits 1 and names `ateam state --help`

#### Scenario: A handoff post whose outcome is unknown

- **WHEN** `ateam state handoff` or `ateam_state(action="handoff")` posts the PR comment and the send times out
- **THEN** the CLI prints `forge PR comment uncertain: <err>; rerun ateam state handoff to post it once` (exit 0) and MCP prints `PR comment: uncertain (<err>)`, never `skipped`, and no commit status is posted
- **AND WHEN** a later post finds that the PR's newest handoff comment has the same body, it posts nothing and reports `posted (already on PR)`, while a different newest body, or a failed read of the comments, posts

#### Scenario: A handoff on a branch with no open PR

- **WHEN** `ateam state handoff` or `ateam_state(action="handoff")` runs on GitHub or Gitea for a branch with no open pull request, including one whose only pull request is merged or closed
- **THEN** no comment is posted on any pull request, the CLI prints no `forge PR comment` line (exit 0), MCP prints `PR comment: skipped (no open PR for branch)`, and no commit status is posted
- **AND WHEN** the read that looks for the open pull request fails, nothing is posted and the CLI prints `forge PR comment skipped: <err>`

#### Scenario: HTTP handoff has the command-line handoff's effects

- **WHEN** a client posts a handoff to `POST /api/handoff`
- **THEN** only its goal, addresses, constraints, done-when, checks, agent, session id and post flag are read; branch, checkpoint, dirty flag, time, staleness and auto-compaction come from the server
- **AND** the session is the request's own `session_id`, never the serve process's environment or lease
- **AND** the handoff is saved with the caller's writer lease released, and unless `post` is false or the forge is local its PR comment and commit statuses are written as `ateam state handoff` writes them, a failed or uncertain post being reported without failing the request

#### Scenario: A corrupt cache is preserved, then recovered

- **WHEN** `.ateam/state.json` fails to parse as JSON and a hook event or state command loads it
- **THEN** its exact bytes are first kept at `.ateam/state.json.corrupt-<first 12 hex of their SHA-256>`, reusing an existing file there only when its bytes are identical, one stderr line names that file, and the command continues from the state a missing cache gets, with the writer and task leases read as usual
- **AND** when the copy cannot be written, the load fails and `.ateam/state.json` keeps its bytes; a read error other than a parse failure still fails the load
- **AND** cards, milestones and holds return at the next sync or refresh, mode returns to `on`, and handoff slots held only in the corrupt cache are not restored

#### Scenario: The git repository is the root from any subdirectory

- **WHEN** an `ateam` command runs in a subdirectory that has its own `AGENTS.md` below a directory holding `.git` (a directory, or a file in a linked worktree)
- **THEN** the directory holding `.git` is the repository root and its `.ateam/` holds the state
- **AND** with no `.git` in any ancestor, the nearest directory holding `AGENTS.md` is the root, else the current directory

#### Scenario: A nested state directory is shown, not read

- **WHEN** `ateam state pickup` or session-start runs from a directory below the resolved repository root, and that directory or an ancestor of it below the root (the root itself excluded) holds `.ateam/state.json`
- **THEN** the output names each such `.ateam` directory as no longer read and lists every one of its handoff slots as `    handoff: <goal> (<agent>@<branch>, <age>)`, or the path alone when the file is unreadable or malformed
- **AND** when the current directory is the root, no nested-state notice is shown
- **AND** nothing under that directory is written, merged or deleted

### Requirement: Board state and authenticated API access

The board SHALL expose state and support card creation, movement, handoff, and mode updates through its API, with the static application served at the root. Without an API token, protected reads and writes SHALL accept only loopback clients that address a loopback host; when a token is configured, every client SHALL supply it. Board helpers SHALL group cards into all six canonical columns, filter by text, agent, forge, and column, and format five-field pickup prompts deterministically.

#### Scenario: Repository and dashboard behavior

- **WHEN** a user manages repositories and operates the dashboard
- **THEN** The board SHALL support persisted repository registration, a selected repository, explicit forge settings, canonical OpenSpec requirement details and Current Ops. Mutations SHALL refuse a stale repository selection; failed persistence SHALL not change registration in memory. Explicit forge removal SHALL survive refresh, while automatic detection SHALL follow origin changes. Sync SHALL address the configured target and SHALL not fall back to a different repository after failure. Current Ops SHALL distinguish the selected checkout's inspected dirty state from uninspected worktrees, and compatible checkpoint SHA abbreviations SHALL not imply drift. Dashboard loads SHALL discard superseded results and clear stale state on failure. Dialogs SHALL contain focus, support Escape, and expose submission feedback.

#### Scenario: Repository selection history

- **WHEN** a user adds and selects another repository, then removes it
- **THEN** state and model routing follow that selection and fall back to the startup repository
- **AND** stale clients cannot write to the newly selected repository

#### Scenario: Tokenless request addressed to another host

- **WHEN** a loopback client sends a protected read or write with no token configured, and its `Host`, or its `Origin` when present, is not `localhost`, `127.0.0.1` or `[::1]`, with or without a port
- **THEN** the request is refused with 403 and writes nothing
- **AND** with a loopback `Host` and no foreign `Origin` it is served, and with a token configured the host is not checked

#### Scenario: Configured token

- **WHEN** a loopback client requests protected state without the configured token
- **THEN** the request is unauthorized

#### Scenario: Merged worktree badge in Current Ops

- **WHEN** Current Ops renders worktrees alongside synced pull-request cards and git branch ancestry
- **THEN** a worktree whose branch PR is merged (and has no newer unmerged commits ahead of `main` or the merged PR head) or whose branch is an ancestor of `main` with no open PR is marked `merged` (`Merged / potentially stale`) with its merge evidence (`Merged via PR #N` or `Branch ancestor of main`) while preserving local dirty status
- **AND** worktrees with an open PR, a closed-unmerged PR, new commits after a merged PR, or unavailable forge evidence are not marked `merged`

#### Scenario: In-flight change read view across worktrees

- **WHEN** a client reads `/api/openspec` while another worktree's branch holds an OpenSpec change on `Hold: OPEN-Q`
- **THEN** the response lists that change once with its branch, its worktree, its `proposal.md` text and its approval state read from that worktree's files
- **AND** the OpenSpec tab sorts changes holding on `OPEN-Q` first and links each to its branch's pull request when the synced cards hold one

#### Scenario: Clearing a card's agent

- **WHEN** a client moves a card with `"agent": ""`
- **THEN** the stored card has no agent, while a move that omits `agent` keeps the stored one
- **AND** when a move fails, the board's agent select shows the stored agent again

#### Scenario: Card links accept only http(s)

- **WHEN** a client creates or upserts a card whose non-empty URL lacks an `http` or `https` scheme and a host, such as `javascript:alert(1)`
- **THEN** the write is refused (400 from `POST /api/cards`) and nothing is stored
- **AND** the board renders a card URL as a link only when it is `http(s)`, whatever the cache already holds

#### Scenario: Current Ops reads each worktree's handoff

- **WHEN** the state carries per-session `handoffs` and Current Ops renders a worktree
- **THEN** it shows the handoff keyed `<agent>@<branch>` for that worktree, else the newest one recorded on that branch
- **AND** a worktree with no handoff shows `no handoff recorded`, never invented verification or constraints

#### Scenario: Board errors read as errors

- **WHEN** a sync, move, card creation, mode switch or state load answers non-2xx, or the state carries `board_sync_error`, `status_write_error` or `hold_scan_error`
- **THEN** the board shows the server's error text as an error, or the field as a warning, not a transient notice
- **AND** a second submit of the new-card form while the first is in flight creates no second card

#### Scenario: Unsynced board and requirement links

- **WHEN** the board has never synced a forge
- **THEN** the state JSON omits `board_synced_at`, so a remote-configured worktree with no PR evidence shows `Forge merge status not synced`
- **AND** a card links to a requirement by its ID only as a whole word, so `GH-1` does not match text naming `GH-12`

#### Scenario: Unknown API paths

- **WHEN** a client requests a path under `/api/` that no route serves
- **THEN** the server answers 404 with a JSON error, not the application's `index.html`
