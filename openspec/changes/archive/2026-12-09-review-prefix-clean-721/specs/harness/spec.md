## ADDED Requirements

### Requirement: Merge check required-checks option

`ateam review gate` SHALL accept `--required-checks <list>` and `--required-checks=<list>`, a comma-separated list of the status checks the rules on `main` must each require, split like `ATEAM_REQUIRED_CHECKS`. The option SHALL take precedence over `ATEAM_REQUIRED_CHECKS`, which keeps its meaning when the option is absent. An option with a missing value, or a value holding no check name, SHALL be a usage error (exit 2) read before any forge call, never a fallback to the forge default.

#### Scenario: Option without the variable

- **WHEN** `ateam review gate --required-checks "CI Status Check" 12` runs with `ATEAM_REQUIRED_CHECKS` unset
- **THEN** the gate requires exactly `CI Status Check` and judges pull request 12

#### Scenario: Option over the variable

- **WHEN** `ateam review gate 12 --required-checks=Required,Gate\ files` runs with `ATEAM_REQUIRED_CHECKS=Required`
- **THEN** the gate requires `Required` and `Gate files`

#### Scenario: Empty or missing value

- **WHEN** `ateam review gate --required-checks "" 12`, `ateam review gate --required-checks=" , " 12`, or `ateam review gate 12 --required-checks` runs
- **THEN** it exits 2 with the usage line and makes no forge call
