## MODIFIED Requirements

### Requirement: Merge gate judges only the default branch

`Merge check` and `Gate files` SHALL run only for pull requests whose base is the default branch (`branches: [main]` under `on.pull_request` in both forges' `merge-check.yml` and `gate-files.yml`). `ateam review gate` SHALL fail a pull request whose base branch differs from the repository's default branch, naming both, and SHALL read the rules (GitHub) or branch protection (Gitea) of the default branch by its name and name that branch in every rule line it prints.

#### Scenario: A side-base pull request earns no pass

- **WHEN** the merge-check and gate-files workflows of either forge are evaluated against the merge-gate contract
- **THEN** each restricts `on.pull_request` to `branches: [main]`

#### Scenario: The gate refuses a non-default base

- **WHEN** `ateam review gate <n>` runs for a pull request whose base is `release` in a repository whose default branch is `main`
- **THEN** it fails, naming `release` and `main`, before reading any rule

#### Scenario: A default branch not named main

- **WHEN** the default branch is `trunk` and the pull request's base is `trunk`
- **THEN** the gate reads `trunk`'s rules (GitHub) or branch protection (Gitea), never `main`'s

#### Scenario: Rule failures name the branch checked

- **WHEN** the default branch is `trunk` and its rules do not require the check, or let a head behind it merge
- **THEN** the failure line names `trunk`, never `main`
