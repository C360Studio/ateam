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
