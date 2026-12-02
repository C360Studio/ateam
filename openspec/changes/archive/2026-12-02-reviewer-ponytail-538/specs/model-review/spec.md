## ADDED Requirements

### Requirement: Proportionate findings under the Ponytail ladder
The reviewer contract SHALL point the reviewer at the Ponytail ladder in `AGENTS.md`, SHALL let a finding on code the diff marks `shortcut:` with an open linked issue block only when a supported input does worse than on the base, listing a shortfall against the issue's eventual fix under `Non-blocking:`, and SHALL ask a first-round finding whose cases are several inputs or states breaking one rule to name the whole family and the smallest correction that closes it.

#### Scenario: Interim short of its eventual fix
- **WHEN** a reviewer finds that a `shortcut:`-marked interim tied to an open issue handles fewer cases than the fix that issue tracks, and no supported input does worse than on the base
- **THEN** the record lists the finding under `Non-blocking:` naming that issue, and the verdict can be `APPROVE`

#### Scenario: Interim worse than the base
- **WHEN** a supported input reaches a `shortcut:`-marked interim and does worse than on the base, such as proceeding where the base refused
- **THEN** the finding can block under the blocking bar

#### Scenario: Family named in round one
- **WHEN** a first-round finding is one of several inputs or states that break the same rule
- **THEN** the record names every case of the family and one smallest correction that closes them together

#### Scenario: Generated contract carries the paragraph
- **WHEN** `ateam init` writes the reviewer contract
- **THEN** the contract points at the Ponytail ladder, scopes `shortcut:` interims to inputs worse than the base, and asks for the whole family in round one
