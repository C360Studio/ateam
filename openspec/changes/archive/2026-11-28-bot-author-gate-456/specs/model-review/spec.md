## ADDED Requirements

### Requirement: Bot-authored pull requests

A pull request the forge types as authored by a bot (`user.type` `Bot`) SHALL be excused only from carrying an `implemented-by:` line. When its description carries one, the merge check SHALL apply every check it applies to any author: format findings, strength once the policy exists, and the different-agent rule under `cross_provider: true`. Without the line it SHALL still need `reviewed-by:` and a review record, and under a policy the check SHALL print that strength was skipped.

#### Scenario: Bot names a weaker reviewer

- **WHEN** a bot-authored pull request says `implemented-by: claude (opus, high)` and `reviewed-by: claude (haiku, low)` under a tiers policy
- **THEN** the merge check fails naming the reviewer as weaker than the implementing run, or, when the policy sets `cross_provider: true`, naming claude as an implementing agent another agent must review

#### Scenario: Bot names no implementer

- **WHEN** a bot-authored pull request has no `implemented-by:` line, one valid `reviewed-by:` line and a review record, under a policy
- **THEN** the merge check reports no review finding and prints that the strength comparison was skipped

#### Scenario: Bot line without a model

- **WHEN** a bot-authored pull request says `implemented-by: claude` with no model
- **THEN** the merge check fails asking for the implementing model, as for any author
