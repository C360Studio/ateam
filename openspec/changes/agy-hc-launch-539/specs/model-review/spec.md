## ADDED Requirements

### Requirement: Gemini reviewer refused under herdr

`ateam review request` SHALL refuse to start a gemini reviewer under host `herdr`, because the gemini CLI cannot pin the reasoning effort the gate ranks and an Antigravity reviewer cannot run unattended there (#539). The refusal SHALL name a codex `--reviewer` and `ATEAM_HOST=cli` as the ways out. The shipped `.agents/hosts/herdr.toml` SHALL describe no gemini launch.

#### Scenario: Gemini reviewer under herdr

- **WHEN** the host is `herdr` and the chosen reviewer, named by `--reviewer` or first eligible, is gemini
- **THEN** `ateam review request` exits 2 naming a codex `--reviewer` and `ATEAM_HOST=cli`, runs no command and prints no tool text
- **AND** with `--dry-run` it prints the same line as a warning and exits 0

#### Scenario: Another reviewer or host

- **WHEN** the reviewer is not gemini, or the host is not `herdr`
- **THEN** `ateam review request` prints the launch as it does today

#### Scenario: Shipped herdr manifest

- **WHEN** the shipped `herdr.toml` `[launch] tool` is read
- **THEN** it names no `gemini -m` and no CLI default effort, and keeps its claude and codex clauses
