## ADDED Requirements

### Requirement: Gemini reviewer launch under herdr

The shipped `.agents/hosts/herdr.toml` SHALL start a gemini reviewer in Antigravity (`agy`) with its model and reasoning effort pinned, inside agy's command sandbox widened only to the review checkout, the git common directory, `.ateam`, hc's directories and, when `go` is on `PATH`, Go's caches, and with its first task passed with `-i`. `ateam review request` SHALL refuse to start a gemini reviewer under herdr when `agy` is not on `PATH`.

#### Scenario: Shipped agy flags

- **WHEN** the shipped `herdr.toml` `[launch] tool` is expanded for a gemini reviewer
- **THEN** its gemini clause names `agy --sandbox`, `--add-dir` for the git common directory, `.worktrees`, `.ateam` and hc's state and install directories, and `--model M --effort E -i`
- **AND** the text names no `gemini -m M` and no CLI default effort
- **AND** its delivery step says an agy `blocked` note at turn 0 is checked with `hc get` before it is answered

#### Scenario: agy missing

- **WHEN** the host is `herdr`, the chosen reviewer is gemini, and `agy` is not on `PATH`
- **THEN** `ateam review request` exits 2 naming `agy` and `--reviewer`, runs no command and prints no tool text
- **AND** with `--dry-run` it prints the same line as a warning and exits 0

#### Scenario: agy present or another reviewer

- **WHEN** `agy` is on `PATH`, or the reviewer is not gemini, or the host is not `herdr`
- **THEN** `ateam review request` prints the launch as it does today
