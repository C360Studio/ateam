## MODIFIED Requirements

### Requirement: Board state and authenticated API access

The board SHALL expose state and support card creation, movement, handoff, and mode updates through its API, with the static application served at the root. Without an API token, protected reads and writes SHALL accept only loopback clients that address a loopback host; when a token is configured, every client SHALL supply it. Board helpers SHALL group cards into all six canonical columns, filter by text, agent, forge, and column, and format five-field pickup prompts deterministically.

#### Scenario: Repository and dashboard behavior

- **WHEN** a user manages repositories and operates the dashboard
- **THEN** The board SHALL support persisted repository registration, a selected repository, explicit forge settings, canonical OpenSpec requirement details and Current Ops. Mutations SHALL refuse a stale repository selection; failed persistence SHALL not change registration in memory. Explicit forge removal SHALL survive refresh, while automatic detection SHALL follow origin changes. Sync SHALL address the configured target and SHALL not fall back to a different repository after failure. Current Ops SHALL distinguish the selected checkout's inspected dirty state from uninspected worktrees, and compatible checkpoint SHA abbreviations SHALL not imply drift. Dashboard loads SHALL discard superseded results and clear stale state on failure. Dialogs SHALL contain focus, support Escape, and expose submission feedback. Benchmarks SHALL run on demand.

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
