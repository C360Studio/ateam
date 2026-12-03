## MODIFIED Requirements

### Requirement: Codex reviewer launch under herdr

The shipped `.agents/hosts/herdr.toml` and `herdr-cli.toml` SHALL start a codex reviewer with no approval prompts, in the `workspace-write` sandbox, network on, git directory, worktrees and state cache writable; `herdr.toml` also outside codex's daemon, `herdr-cli.toml` with its update check off. `ateam review request` SHALL refuse a codex reviewer under `herdr` or `herdr-cli` whose checkout hooks codex (`hooks/list`) does not trust, reading the Codex config only when codex cannot answer.

#### Scenario: Shipped codex flags

- **WHEN** the shipped `herdr.toml` or `herdr-cli.toml` `[launch] tool` is read
- **THEN** its codex clause names `-a never`, `-s workspace-write`, `sandbox_workspace_write.network_access=true`, and `--add-dir` for the git common directory, `.worktrees` and `.ateam`
- **AND** `herdr.toml`'s codex clause also names `--no-daemon`
- **AND** `herdr-cli.toml`'s codex clause also names `-c check_for_update_on_startup=false`, and no other clause of either manifest names `check_for_update_on_startup`

#### Scenario: Untrusted checkout

- **WHEN** the host is `herdr` or `herdr-cli`, the chosen reviewer is codex, and codex lists for the checkout a hook from any source that is not both enabled and `trusted` (including `modified`, an approval a later edit revoked), or lacks an enabled, trusted ateam hook for any one of `session-start`, `before-prompt`, `pre-compact` or `turn-end`, or lists no hook at all
- **AND** this holds whatever doctor's hook-file check found, including a `.codex/hooks.json` that lost one ateam hook
- **THEN** `ateam review request` exits 2 naming the checkout, each such event with codex's status, and `--reviewer`, runs no command and prints no tool text
- **AND** with `--dry-run` it prints the same line as a warning and exits 0

#### Scenario: Hooks from the user scope

- **WHEN** codex lists the ateam hooks with source `user` (from `$CODEX_HOME/hooks.json`), all four events covered across the sources codex lists, and every listed hook enabled and `trusted`
- **THEN** `ateam review request` treats the checkout's hooks as trusted

#### Scenario: Codex cannot answer

- **WHEN** `codex` is not on `PATH`, does not answer within 5 seconds, returns a JSON-RPC error or config errors, or lists a hook without `enabled` or `trustStatus`
- **THEN** `ateam review request` decides from the Codex config as `ateam doctor` does, and refuses only when that read is `untrusted`

#### Scenario: Trusted checkout or another reviewer

- **WHEN** the checkout's codex hooks are trusted, or the reviewer is not codex, or the host is neither `herdr` nor `herdr-cli`
- **THEN** `ateam review request` prints the launch as it does today
