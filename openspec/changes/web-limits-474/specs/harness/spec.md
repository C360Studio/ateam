## MODIFIED Requirements

### Requirement: Two-tool MCP context budget

`ateam mcp` SHALL expose exactly two tools (`ateam_state` and `ateam_task`) whose serialized JSON schema is strictly under 300 tokens (~1,200 bytes), alongside zero-turn-tax MCP Prompts and Resources.

#### Scenario: MCP tools/list token check

- **WHEN** a client requests `tools/list` from `ateam mcp`
- **THEN** the response contains `ateam_state` and `ateam_task` and its estimated token count (`bytes / 4`) is `< 300`

#### Scenario: MCP server build provenance and stale binary warning in pickup

- **WHEN** `ateam mcp` handles a `pickup` tool call or resource read
- **THEN** it captures `state.BuildRevision()` at server startup, reports `build=<disk-sha> mcp=<server-sha>` in the `[ateam]` pickup header line (`build=absent` when there is no `./bin/ateam`, `build=unreadable` when its `--version` fails or names no build, in which case staleness is judged against checkout `HEAD`; `ateam doctor` reports the same label as `disk_build` and warns on `unreadable`), and appends `WARNING: MCP server binary is stale; restart the client to pick up <sha>` when the running server's build commit differs from the `./bin/ateam` binary on disk or, in the ateam checkout only, from checkout `HEAD`

#### Scenario: MCP stale warning checks only the ateam checkout

- **WHEN** `ateam mcp` handles a `pickup` tool call or resource read in a checkout whose root `go.mod` does not declare `module github.com/c360studio/ateam` (or that has no `go.mod`)
- **THEN** it does not compare the server's build with checkout `HEAD`, so a `module`, `dev`, `unknown` or commit build with no `./bin/ateam` appends no `MCP server binary is stale` warning, and the `build=<disk> mcp=<server>` header is unchanged
- **AND** when a `./bin/ateam` exists whose build differs from the server's, the warning still names that disk build

#### Scenario: CLI and MCP report the release version from the build

- **WHEN** `ateam version` runs or `ateam mcp` answers `initialize`
- **THEN** both report the same release version, which is the `-ldflags` value of `state.Version` when one is stamped, else the main module version embedded by the Go toolchain when it is neither empty nor `(devel)`, else `dev`, so a build of a release tag reports that tag without a source edit; `task build` stamps `state.Version` from `git describe --tags --always --dirty`, so a build in a linked worktree reports its own checkout rather than the parent checkout Go's VCS stamping would read
- **AND** MCP `serverInfo.version` reads `<version> (<build>)`, with the same build label as `ateam version`

#### Scenario: MCP refuses invalid handoff arguments

- **WHEN** an `ateam_state` call carries arguments that do not decode (a wrong-type `goal` or `post`), or a `handoff` call carries a missing or blank `goal`
- **THEN** the tool returns `isError: true` naming the problem before refreshing state, writing the cache, releasing the writer lease, or posting to a forge, and the previous checkpoint and `writer.json` are unchanged
- **AND** a `handoff` with a nonblank `goal` and the other actions behave as before, and `required` in the schema stays `["action"]`


#### Scenario: MCP prompt names come only from the prompt list

- **WHEN** a client sends `prompts/get` with a `name` that `prompts/list` does not return, such as `../../README` or an empty name
- **THEN** the server returns a JSON-RPC error naming the unknown prompt and reads no file
- **AND** each name `prompts/list` returns still resolves to its `.agents/skills/<name>/SKILL.md`

### Requirement: Constant-time forge webhook verification and rate limiting

`ateam serve` SHALL default to loopback, enforce same-origin and JSON content type on browser mutations, and authenticate GitHub/Gitea webhook requests with constant-time HMAC-SHA256 verification and per-IP fixed-window rate limiting. Authentication SHALL fail closed unless unsigned webhooks are explicitly enabled.

#### Scenario: Webhook defaults and explicit override

- **WHEN** the server starts with default configuration
- **THEN** it binds to `127.0.0.1:8420`, requires `Content-Type: application/json` and same-origin for browser POST mutations, and limits webhook requests to 60 per minute per IP
- **AND** `/api/webhooks/gitea` verifies `X-Gitea-Signature` and `/api/webhooks/github` verifies `X-Hub-Signature-256` using `hmac.Equal` with `ATEAM_WEBHOOK_SECRET`
- **AND** unsigned requests are refused unless `ATEAM_ALLOW_UNSIGNED_WEBHOOKS=1`

#### Scenario: Valid signed Gitea webhook payload

- **WHEN** `POST /api/webhooks/gitea` receives a payload signed with `ATEAM_WEBHOOK_SECRET`
- **THEN** the matching `BoardCard` column and labels update atomically in `.ateam/state.json` under `.ateam/state.lock` and the response reports `merge_allowed` based on fail-closed OpenSpec `Hold:` scanning: `false` while any hold is active or the Hold scan has failed, when the response also carries the scan error in `hold_scan_error`


#### Scenario: Bounded request bodies and connection timeouts

- **WHEN** a JSON mutation request body exceeds 1 MiB, or a client holds a connection open without finishing its request
- **THEN** the endpoint returns 413 and writes nothing, and the server closes a request not read within 30 seconds, a response not written within 90 seconds and an idle keep-alive connection after 120 seconds

#### Scenario: Listen address printed as bound

- **WHEN** `ateam serve --addr` names an address, including `:8420` with no host
- **THEN** it prints the address the listener actually bound, and when that address is not loopback it prints a warning on standard error that the board is reachable from other hosts

#### Scenario: Webhook limiter memory and replayed deliveries

- **WHEN** webhook clients stop sending for longer than the rate-limit window, or a delivery whose body was already accepted is sent again
- **THEN** the limiter drops the idle clients' entries, and a repeated body among the last 1024 accepted ones returns 200 with `duplicate: true` without updating any card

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


#### Scenario: Approval does not hold the board lock across forge calls

- **WHEN** an approval is waiting on the forge
- **THEN** other board reads and writes are served without waiting for it, and the approval's forge write is still refused with 409 when a file it read changed meanwhile
