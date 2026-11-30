## ADDED Requirements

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

- **WHEN** `.agents/hosts/enjoy.toml`, `.agents/hosts/herdr.toml`, or `.agents/hosts/t3code.toml` expands `[launch] tool`
- **THEN** the text holds the expanded `{notify}` and no bare `ateam review notify`
- **AND** herdr's finish line passes the new pane's id as `--from`
