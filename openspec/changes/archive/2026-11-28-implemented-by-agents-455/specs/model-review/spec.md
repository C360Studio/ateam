## ADDED Requirements

### Requirement: Every implementing run on the implemented-by line

The merge check SHALL read every `<agent> (<model>, <effort>)` group on the `implemented-by:` line as implementing runs, the first at the line start, and SHALL compare the reviewer with each of them. An agent named on the line without its own group SHALL be a finding. When the policy sets `cross_provider: true`, the reviewer SHALL be an agent that none of the groups names. `ateam review request` SHALL read the line the same way.

#### Scenario: Two implementing agents

- **WHEN** the description says `implemented-by: claude (sonnet, low), codex (gpt-6-astra, high)` and `reviewed-by: claude (sonnet, low)`
- **THEN** the merge check fails: under `cross_provider: true` naming claude as an implementing agent and gemini as the one to review, and without it naming the reviewer as weaker than codex's run

#### Scenario: Agent named without its run

- **WHEN** the `implemented-by:` line names an agent outside every `(<model>, <effort>)` group, as in `claude (opus, high) with codex`
- **THEN** the merge check fails naming that agent and the group it needs

#### Scenario: No agent left to review

- **WHEN** the policy sets `cross_provider: true` and the `implemented-by:` line names claude, codex and gemini
- **THEN** the merge check fails saying no agent other than the implementing ones can review

#### Scenario: Request reads every run

- **WHEN** `ateam review request` reads a description naming claude and codex runs under `cross_provider: true`
- **THEN** `eligible` lists only gemini models not below either run's tier, at the higher band
