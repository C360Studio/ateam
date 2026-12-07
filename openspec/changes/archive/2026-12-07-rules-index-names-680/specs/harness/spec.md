## MODIFIED Requirements

### Requirement: Agent initialization and configuration parity

Initialization SHALL write usable canonical instructions, skill adapters, hook settings, and OpenSpec scaffolding. Parity checks SHALL reject missing AGENTS imports, instruction size overflow, mismatched rule row counts, copied adapter checklists, missing native hook configuration, placeholder workflow content, and documented hook event drift.

#### Scenario: Generated configuration

- **WHEN** a repository is initialized with default templates
- **THEN** its agent configuration passes parity checks

#### Scenario: Shipped review-pr skill

- **WHEN** a repository is initialized with default templates
- **THEN** `.agents/skills/review-pr/SKILL.md` is written with the same body this repository uses, with thin adapters at `.claude/skills/review-pr/SKILL.md` and `.gemini/commands/review-pr.toml`, and parity checks reject a canonical `review-pr` skill that loses its numbered steps or the record grammar markers `reviewed-by:` and `Reviewed at`

#### Scenario: Build provenance and duplicate server detection in doctor

- **WHEN** `ateam version`, `session-start`, or `ateam doctor` runs
- **THEN** build provenance (`vcs.revision` or `-ldflags` commit) is reported in `ateam version` and the `[ateam]` session-start line (or `unknown` when built without VCS metadata), and `ateam doctor` lists running `ateam serve` and `ateam mcp` processes (with their build commits) and warns when the binary has no build provenance (`binary has no build provenance; build with task build`), when the binary commit is behind checkout `HEAD` (`binary <build> is behind HEAD <head>; <advice>`, where the advice names the binary to rebuild or replace per Requirement: Build provenance names the binary the hooks run) or not an ancestor of checkout `HEAD`, when hook latency exceeds `10000 us` (`<10ms` budget), when a running `ateam mcp` process is stale, or when multiple `ateam serve` processes are running concurrently

#### Scenario: Stale or missing binary build provenance warning at session start

- **WHEN** `ateam hook --event session-start` runs in the ateam checkout (root `go.mod` declares `module github.com/c360studio/ateam`) with a resolved `HEAD` commit
- **THEN** it compares the embedded build commit (`state.BuildRevision()`) against `ReadFastGitHead` without spawning a git subprocess, emits `binary <build> is behind HEAD <head>; <advice>` (the advice names the binary to rebuild or replace per Requirement: Build provenance names the binary the hooks run) when the binary commit differs from `HEAD`, emits `binary has no build provenance; build with task build` when build provenance is `unknown` or `dev`, and emits neither line when the binary commit matches `HEAD`

#### Scenario: Build provenance checks only the ateam checkout

- **WHEN** the session-start hook or `ateam doctor` runs in a checkout whose root `go.mod` does not declare `module github.com/c360studio/ateam` (or that has no `go.mod`)
- **THEN** neither compares the binary's build commit with the checkout's `HEAD`: the hook prints neither a `binary <build> is behind HEAD` line nor a `binary has no build provenance` line, doctor prints no not-an-ancestor warning and reports `build_provenance: not applicable (binary is not built from this checkout)`, and the module path is read from `go.mod` with a line scan, without spawning a subprocess
- **AND** in the ateam checkout both checks behave as before

#### Scenario: Forced init backs up hand-written harness documents

- **WHEN** `ateam init --force` would replace an existing file, for example `AGENTS.md`, a contract under `.agents/contracts/`, a skill under `.agents/skills/` or `openspec/config.yaml`, and the existing content differs from the template
- **THEN** the existing bytes are first written to `<name>.ateam-backup-<YYYYMMDD-HHMMSS>` beside the file, and the init result lists each backup path under `backed_up`
- **AND** every backup is written, synced and closed before any file is written, so if any backup cannot be written init fails without replacing any file, and a partly written backup is removed
- **AND** a file whose content already equals the template gets no backup, nor does a client configuration file, which `--force` never replaces
- **AND** when init fails after making backups, it still reports their paths, and `backed_up` is an empty list rather than `null` when nothing was backed up

#### Scenario: Init appends a missing ignore entry by whole line

- **WHEN** `ateam init` adds `.ateam/`, `.worktrees/` and `.enjoy-logs/` to `.gitignore`
- **THEN** an entry counts as present only when a line equals it once trimmed, so a comment or a longer path that contains it does not suppress it
- **AND** when `.gitignore` exists but cannot be read, init fails with the read error and does not write it

#### Scenario: Forced init replaces a symlinked file instead of writing through it

- **WHEN** `ateam init --force` would replace a generated file whose path is a symbolic link, for example an `AGENTS.md` that links to a shared rules file outside the repository
- **THEN** init removes the link and writes the template as a regular file at that path, so the link's target is never opened for writing and keeps its bytes
- **AND** a symlinked file whose target differs from the template is still backed up first, and the backup holds the target's bytes

#### Scenario: Init never writes through a symlinked .gitignore

- **WHEN** `ateam init` finds `.gitignore` is a symbolic link, live or dangling, and the link's target lacks one of `.ateam/`, `.worktrees/` and `.enjoy-logs/`
- **THEN** init writes neither the link nor its target, so the target keeps its bytes and a dangling link's target is not created
- **AND** init still succeeds and prints on stderr `ateam init: warning:` naming the link and each missing line to add by hand
- **AND** a symlinked `.gitignore` that already has every entry gets no warning

#### Scenario: Gemini context file uses the nested key

- **WHEN** `ateam init` writes `.gemini/settings.json`, or doctor checks a Gemini settings file
- **THEN** init writes `"context": {"fileName": "AGENTS.md"}` and no top-level `contextFileName`, because Gemini CLI reads only the nested key
- **AND** doctor accepts only a `context.fileName` of `AGENTS.md`; a file that names `AGENTS.md` only in the top-level `contextFileName` fails with `missing context.fileName AGENTS.md (Gemini CLI ignores the top-level contextFileName)`

#### Scenario: Quoted ateam commands parse

- **WHEN** `AGENTS.md`, `.agents/protocol.md`, a contract under `.agents/contracts/` or a skill under `.agents/skills/` quotes an inline `ateam` command
- **THEN** `task verify` fails when ateam's own flag definitions would reject it: an unknown flag, a flag after the first positional argument, or a value flag missing its value before the next token; a span ending on a value flag is accepted as a reference to that flag

#### Scenario: The rules index names only existing test files

- **WHEN** `task verify` runs in this repository and the enforcement column of `.agents/rules-index.md` names a test file, a backticked path ending in `_test.go` or in `.test.` or `.spec.` plus a JavaScript or TypeScript extension, that does not exist
- **THEN** the unit tests fail, naming the path and its row
- **AND** they also fail when the index names no test file at all
- **AND** they fail, naming the function and its row, when the column names a backticked `Test`, `Fuzz` or `Example` function that no `_test.go` file declares in the directory of the path named before it in the same cell, or that has no path before it in that cell
- **AND** `ateam doctor` and the index `ateam init` writes are unchanged
