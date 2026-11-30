## ADDED Requirements

### Requirement: Codex reviewer launch under herdr

The shipped `.agents/hosts/herdr.toml` SHALL start a codex reviewer with no approval prompts, in the `workspace-write` sandbox with network on, and with the shared git directory, the worktrees folder and the state cache writable. `ateam review request` SHALL refuse to start a codex reviewer under herdr in a checkout whose codex hooks are not trusted.

#### Scenario: Shipped codex flags

- **WHEN** the shipped `herdr.toml` `[launch] tool` is read
- **THEN** its codex clause names `-a never`, `-s workspace-write`, `sandbox_workspace_write.network_access=true`, and `--add-dir` for the git common directory, `.worktrees` and `.ateam`

#### Scenario: Untrusted checkout

- **WHEN** the host is `herdr`, the chosen reviewer is codex, and Codex has not trusted the checkout's `.codex/hooks.json`
- **THEN** `ateam review request` exits 2 naming the checkout and `--reviewer`, runs no command and prints no tool text
- **AND** with `--dry-run` it prints the same line as a warning and exits 0

#### Scenario: Trusted checkout or another reviewer

- **WHEN** the checkout's codex hooks are trusted, or the reviewer is not codex, or the host is not `herdr`
- **THEN** `ateam review request` prints the launch as it does today
