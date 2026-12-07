## ADDED Requirements

### Requirement: Prefix-clean coordinator invocations

`ateam_state` SHALL expose the coordinator loop's `sync`, `next` and `queue_check` actions with the same results as `ateam state sync`, `ateam state next` and `ateam state queue-check`, and `ateam` SHALL accept a leading `-C <dir>` that runs the command as if started in `<dir>`, so a coordinator never needs `cd <dir> &&` before a command.

#### Scenario: MCP runs the coordinator loop

- **WHEN** a client calls `ateam_state` with `action` `sync`, `next` (optionally with `milestone`) or `queue_check`
- **THEN** the result is the text or JSON the matching CLI command prints, a forge-sync failure on `next` or `queue_check` appends the CLI's `WARNING: forge sync failed` line, and the call is a tool error exactly where the CLI exits non-zero (an unknown or ambiguous milestone, no sync yet)
- **AND** the `tools/list` estimate stays `< 300` tokens

#### Scenario: -C selects the checkout

- **WHEN** `ateam -C <dir> state pickup` runs from any directory and `<dir>` is a linked worktree root
- **THEN** it reports that worktree, exactly as `ateam state pickup` started in `<dir>`

#### Scenario: -C rejects a bad folder before running

- **WHEN** `-C` has no value, or names a path that does not exist or is not a directory
- **THEN** `ateam` exits 2 with a message naming the path and runs no command
