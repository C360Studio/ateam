# Delta: harness

## ADDED Requirements

### Requirement: One gate-file list

`scripts/gate-files.sh` SHALL hold the only machine-read list of gate files: `.agents/review-policy.json`, `scripts/merge-check.sh`, `scripts/gate-files.sh`, `.github/workflows/`, `.gitea/workflows/`, `internal/review/`, `.agents/hosts/`, `Taskfile.yml` and `cmd/ateam/review.go`. `AGENTS.md`, `.agents/rules-index.md`, protocol § 4 *Gate files* and this Requirement SHALL name the same set, and a test SHALL fail when any of them differs from the script.

#### Scenario: The build recipe Required runs is a gate file

- **WHEN** a pull request changes `Taskfile.yml` or `cmd/ateam/review.go`
- **THEN** `Gate files` fails until the owner's `gate-change-approved` label and a comment naming the live head are on it

#### Scenario: A copy of the list drifts

- **WHEN** a name is in the script and missing from `AGENTS.md`, `.agents/rules-index.md`, protocol § 4 or this Requirement, or the reverse
- **THEN** `task test:unit` fails naming the copy and the name

#### Scenario: The merge check's forge and token code is gated

- **WHEN** a pull request changes the forge detection or read-token code `ateam review gate` calls
- **THEN** the change is under `internal/review/` and `Gate files` waits for the owner
