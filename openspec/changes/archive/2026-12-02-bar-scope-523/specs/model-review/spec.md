## MODIFIED Requirements

### Requirement: Review blocking bar and round scope
The reviewer contract SHALL define the findings that block approval, SHALL let its corruption and never-cut clauses block only a defect the diff introduces, worsens or hides or one inside a boundary the pull request claims, and SHALL require every other finding to be listed as non-blocking. From the second round, the reviewer SHALL first confirm each prior finding closed and then read the commits since its last record, reading the full diff only when they touch files outside it or on request.

#### Scenario: Corner already caught
- **WHEN** a finding is refused by an existing later check and the spec makes no load-bearing promise about the earlier refusal
- **THEN** the record lists it as non-blocking and the verdict can be `APPROVE`

#### Scenario: Defect predates the change
- **WHEN** a reviewer finds data loss on a path the diff reaches but neither introduced, worsened nor hid, and the pull request's title, issue and spec delta claim no boundary around it
- **THEN** the record lists it under `Non-blocking:` as `predates this change` with the base commit, and the verdict can be `APPROVE`

#### Scenario: Blocking finding names its condition
- **WHEN** a corruption or never-cut finding blocks
- **THEN** the record names which condition it meets: introduced by the diff, made worse or harder to detect by it, or inside a boundary the pull request's title, issue or spec delta claims to enforce

#### Scenario: Generated contract carries the scope
- **WHEN** `ateam init` writes the reviewer contract
- **THEN** the contract scopes the corruption and never-cut clauses to the three conditions and asks the record to name the one met

#### Scenario: Re-review message
- **WHEN** `ateam review request --reviewer-session` sends the re-review text after `REQUEST CHANGES`
- **THEN** the text asks the reviewer to confirm its prior findings closed and review `<record>..<head>`, and does not ask for the full base-to-head diff
- **AND WHEN** it sends the text after `APPROVE`
- **THEN** the text asks the reviewer to review `<record>..<head>` without asking it to confirm findings closed, and does not ask for the full base-to-head diff

