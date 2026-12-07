## ADDED Requirements

### Requirement: Command-line help and doctor exit status

Every `ateam` command and subcommand SHALL print its usage and exit 0 on `-h`, `--help` or `help`, with no other effect, and usage SHALL name every command and `state` subcommand. `ateam doctor` SHALL exit 1 on a violation only with `--check`. `ateam review gate` SHALL read `--awaiting` in any position and exit 2 with usage on extra arguments, before any forge call.

#### Scenario: Help on a subcommand

- **WHEN** `ateam review --help`, `ateam review gate --help`, `ateam task --help`, `ateam mcp --help`, `ateam mutate --help`, `ateam doctor --help` or `ateam state sync --help` runs
- **THEN** it prints usage naming that command's subcommands or flags and exits 0
- **AND** no forge is contacted, no task runs, and no MCP server starts

#### Scenario: Doctor without and with check

- **WHEN** `ateam doctor` runs in a repository whose report has a violation
- **THEN** it prints the report with `"passed": false` and exits 0
- **AND WHEN** `ateam doctor --check` runs there, it prints the same report and exits 1

#### Scenario: Merge check arguments

- **WHEN** `ateam review gate 7 --awaiting` runs
- **THEN** it judges pull request 7 as the `--awaiting` probe, as `ateam review gate --awaiting 7` does
- **AND** `ateam review gate 7 8` and `ateam review gate --bogus 7` exit 2 with usage and contact no forge
