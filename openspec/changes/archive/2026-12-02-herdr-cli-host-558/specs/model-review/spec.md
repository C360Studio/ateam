## MODIFIED Requirements

### Requirement: Reviewer notify commands name the host

Every `ateam review notify` command that `ateam review request` hands a reviewer SHALL begin `ATEAM_HOST=<host> <ateam command> review notify`, where `<host>` is the detected host and `<ateam command>` is `ateam_command` from `.agents/ateam.json`, else `ateam`. A host manifest's launch text SHALL get it from the `{notify}` placeholder, and the re-review text SHALL use it for both of its notify commands.

#### Scenario: Configured command under herdr

- **WHEN** `ATEAM_HOST=herdr`, `.agents/ateam.json` sets `ateam_command` to `scripts/ateam`, and the herdr manifest's launch tool holds `{notify}`
- **THEN** the printed tool text holds `ATEAM_HOST=herdr scripts/ateam review notify`

#### Scenario: No settings file

- **WHEN** `.agents/ateam.json` does not exist and the detected host is `enjoy`
- **THEN** `{notify}` expands to `ATEAM_HOST=enjoy ateam review notify`

#### Scenario: Re-review text

- **WHEN** `ateam review request --reviewer-session <id>` sends the re-review text on host `herdr` with `ateam_command` set to `scripts/ateam`
- **THEN** both the record command and the decline command in the text begin `ATEAM_HOST=herdr scripts/ateam review notify`

#### Scenario: Shipped manifests

- **WHEN** `.agents/hosts/enjoy.toml`, `.agents/hosts/herdr.toml`, `.agents/hosts/herdr-cli.toml`, or `.agents/hosts/t3code.toml` expands `[launch] tool`
- **THEN** the text holds the expanded `{notify}` and no bare `ateam review notify`
- **AND** herdr's finish line passes the reviewer's hc terminal name, `review-pr-<pr>-` followed by the launch's unix seconds, as `--from`
- **AND** herdr's launch is one `hc run --bg` call that carries the prompt and wraps the agent CLI in `env ATEAM_ROLE=review`, and its notify command is `hc send {return_to}`
- **AND** herdr-cli's launch splits a pane from `{return_to}` with `--env ATEAM_ROLE=review`, starts the agent there with `herdr agent start`, sends the prompt with `herdr agent prompt`, and its finish line passes the new pane id as `--from`; its notify command is `herdr agent prompt {return_to}`

### Requirement: Codex reviewer launch under herdr

The shipped `.agents/hosts/herdr.toml` and `.agents/hosts/herdr-cli.toml` SHALL start a codex reviewer with no approval prompts, in the `workspace-write` sandbox with network on, and with the shared git directory, the worktrees folder and the state cache writable; `herdr.toml` SHALL also start it outside codex's daemon. `ateam review request` SHALL refuse to start a codex reviewer under `herdr` or `herdr-cli` in a checkout whose codex hooks are not trusted.

#### Scenario: Shipped codex flags

- **WHEN** the shipped `herdr.toml` or `herdr-cli.toml` `[launch] tool` is read
- **THEN** its codex clause names `-a never`, `-s workspace-write`, `sandbox_workspace_write.network_access=true`, and `--add-dir` for the git common directory, `.worktrees` and `.ateam`
- **AND** `herdr.toml`'s codex clause also names `--no-daemon`

#### Scenario: Untrusted checkout

- **WHEN** the host is `herdr` or `herdr-cli`, the chosen reviewer is codex, and Codex has not trusted the checkout's `.codex/hooks.json`
- **THEN** `ateam review request` exits 2 naming the checkout and `--reviewer`, runs no command and prints no tool text
- **AND** with `--dry-run` it prints the same line as a warning and exits 0

#### Scenario: Trusted checkout or another reviewer

- **WHEN** the checkout's codex hooks are trusted, or the reviewer is not codex, or the host is neither `herdr` nor `herdr-cli`
- **THEN** `ateam review request` prints the launch as it does today
