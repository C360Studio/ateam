## ADDED Requirements

### Requirement: Quoted dissent and malformed later records

The merge check SHALL NOT read a line whose first non-blank character is `>` when it identifies a review record's agent, designated commit, verdict, model or effort; pickup and `ateam review notify` SHALL read records the same way. A comment later than the chosen record that names the reviewer on a `reviewed-by:` line or the review heading and carries a `Verdict:` line, quoted or not, yet is not a record by the reviewer designating one pull request commit, SHALL be a finding.

#### Scenario: Quoted dissent keeps the rejection

- **WHEN** a codex record with `Verdict: APPROVE` at the head is followed by a codex record with `Verdict: REQUEST CHANGES` at the head that quotes `> reviewed-by: gemini (…)` and `> Verdict: APPROVE`
- **THEN** the merge check fails naming `Verdict: REQUEST CHANGES` on GitHub and Gitea

#### Scenario: Quoted older head

- **WHEN** the later rejecting record quotes `> Head: <an older commit of the pull request>`
- **THEN** the merge check fails naming `Verdict: REQUEST CHANGES`

#### Scenario: Malformed later record

- **WHEN** a comment after the chosen record names `reviewed-by: codex` and has a `Verdict:` line but names a second agent unquoted, designates two commits, or designates a commit outside the pull request
- **THEN** the merge check fails naming that comment and why it is not a record

#### Scenario: Quoting approval passes

- **WHEN** the latest record approves the head and quotes another reviewer's rejection as dissent
- **THEN** the merge check accepts it
