## MODIFIED Requirements

### Requirement: Doctor checks the verify target
`ateam doctor` SHALL add a violation when the repository root has no `Taskfile.yml`, or has one whose task list, as `ateam task` discovers it, names no `verify` task, because the shipped skills and protocol run `task verify` by name.

#### Scenario: No Taskfile
- **WHEN** `ateam doctor --check` runs in a repository with no `Taskfile.yml` at its root
- **THEN** it reports the violation `Taskfile.yml: missing; the shipped skills and protocol run task verify` and exits non-zero

#### Scenario: Taskfile without a verify task
- **WHEN** the root `Taskfile.yml` defines `check` and no `verify`
- **THEN** it reports the violation `Taskfile.yml: no verify target; the shipped skills and protocol run task verify` and exits non-zero

#### Scenario: Verify task present
- **WHEN** the root `Taskfile.yml` defines `verify`, or includes a file that defines it in a way the Task executable lists as `verify`
- **THEN** doctor adds no verify-target violation

#### Scenario: Generated instructions name no other task target
- **WHEN** `ateam init` writes its files into an empty repository
- **THEN** no written file names a `task` target other than `verify`, and the README Quick start's sample `verify` target runs `ateam state spec-check`, `ateam test-spec` and `ateam doctor --check`

#### Scenario: Generated instructions name no script init does not ship
- **WHEN** `ateam init` writes its files into an empty repository
- **THEN** no written file names a `scripts/` path other than `scripts/gate-files.sh`, whose every mention is conditional on the script existing, and the generated `merge:check+review` rows cite `ateam review gate`
