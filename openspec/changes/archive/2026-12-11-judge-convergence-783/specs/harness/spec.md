## MODIFIED Requirements

### Requirement: Judge approvals under the hold-my-beer opt-in

A `Judged-by:` line in `proposal.md` SHALL count as approval only while `.agents/review-policy.json` sets `hold_my_beer: true`. It SHALL bind to the same digest as `Approved-by:`, which leaves both lines out, and SHALL never be shown as the owner's. While the opt-in is off, `spec-check` SHALL fail a filled `Judged-by:`. With Ponytail mode on, the shipped judge contract SHALL approve a design only when it is the simplest correct one.

#### Scenario: Judged approval with the opt-in on

- **WHEN** the policy sets `hold_my_beer: true`, `Approved-by:` is empty, and `Judged-by: codex (gpt-6-astra, high) sha256:<current digest>` is filled
- **THEN** `spec-check` passes, the queue labels the change judged, and `ateam/proposal` reads `judged by codex (gpt-6-astra, high)`

#### Scenario: Judged approval with the opt-in off

- **WHEN** the policy lacks `hold_my_beer` and `Judged-by:` is filled
- **THEN** `spec-check` exits 1 naming the change and `judged approval without hold_my_beer`

#### Scenario: The digest ignores both approval lines

- **WHEN** a `Judged-by:` or `Approved-by:` line is filled or emptied and nothing else changes
- **THEN** the digest `spec-queue` prints is unchanged

#### Scenario: Merge check names a judged change

- **WHEN** a code pull request touches a change whose `proposal.md` has an empty `Approved-by:` and a filled `Judged-by:`
- **THEN** the merge check notes that the change was judged by the named agent, not owner-reviewed, and its exit status is unchanged

#### Scenario: Init ships the simplicity question

- **WHEN** `ateam init` runs in an empty directory
- **THEN** `.agents/contracts/judge.md` tells a judge, when `ateam state mode` reports `on`, to answer for a proposal, design question or developer's question both whether it is correct and whether it is the simplest correct design, walking the Ponytail decision ladder in `AGENTS.md` for each decision
- **AND** to name each mechanism no binding rule, owner ruling or accepted design requires, with replacement wording that removes it, and to write no `Judged-by:` line while one remains
- **AND** to ask first whether a mechanism needs to exist when earlier rulings on the same change argued its details

#### Scenario: Init ships the judge round limit

- **WHEN** `ateam init` runs in an empty directory
- **THEN** `.agents/contracts/coordinator.md` stops a unit for the owner at a third judge ruling of No on one change, hold-my-beer included, offering an outside design read first, one more judge round second and cutting the change to what the rulings accept third
- **AND** `.agents/skills/coordinate/SKILL.md` counts those rulings before starting a judge and lets one more round allow exactly one judge
- **AND** `.agents/contracts/architect.md` starts a round-limit read after that limit as after a third rejected review, reading the rulings

#### Scenario: Init ships the third-rejection judge rules

- **WHEN** `ateam init` runs in an empty directory
- **THEN** `.agents/contracts/coordinator.md` starts the judge for a third `Verdict: REQUEST CHANGES` on a provider different from both the implementer and the reviewer when the host offers one, otherwise on a model different from both, and otherwise stops for the owner
- **AND** it stops a fourth or later `Verdict: REQUEST CHANGES` on one pull request for the owner, never a judge, hold-my-beer included
- **AND** `.agents/contracts/judge.md` asks at a third `Verdict: REQUEST CHANGES` whether the mechanism the rounds argued needs to exist, and a ruling ordering an outside design read includes `review-rounds-continue: 3`
- **AND** `.agents/skills/coordinate/SKILL.md` requests the round after a judge's ruling with the `--reviewer-session` line while that session is live, and after an outside design read only once the revised proposal is approved
