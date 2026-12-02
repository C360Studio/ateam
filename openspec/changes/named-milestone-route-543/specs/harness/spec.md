## ADDED Requirements

### Requirement: Milestone-scoped next issue

`ateam state next --milestone <title>` SHALL apply the next-issue rules to the open milestone with that title, compared case-insensitively, whatever any `After:` line says. It SHALL name nothing, with the reason `milestone has no order`, when that milestone has open issues and no `Order:` line. Any argument `next` does not define SHALL exit 2 with usage on stderr.

#### Scenario: A named milestone is walked on its own

- **WHEN** two ordered milestones A and B leave the order ambiguous and `ateam state next --milestone b` runs
- **THEN** it names B's first startable issue, matching the title case-insensitively, and exits 0

#### Scenario: A named milestone without an order

- **WHEN** milestone B has open issues and no `Order:` line and `ateam state next --milestone B` runs
- **THEN** it prints `next: none (milestone has no order)`, names no issue, and exits 0

#### Scenario: An unknown argument fails

- **WHEN** `ateam state next --bogus` or `ateam state next extra` runs
- **THEN** it exits 2 with usage on stderr and prints no next issue, while `--help` prints usage and exits 0

### Requirement: Named milestone routing in coordinate and judge

`ateam init` SHALL ship a `coordinate` skill whose queue step, when the owner names a milestone, runs `ateam state next --milestone <title>` and treats `milestone has no order` as a milestone-order gate, never coordinating another milestone's issue in its place. It SHALL ship a judge contract that records `Compare: not applicable` for a ruling on no implementing run, and that after an `Order:` edit runs `ateam state next` and edits `After:` lines until one ordered milestone is first.

#### Scenario: Init ships the named-milestone route

- **WHEN** `ateam init` runs in an empty directory
- **THEN** `.agents/skills/coordinate/SKILL.md` step 1 names `ateam state next --milestone` and the milestone-order gate, `.agents/contracts/judge.md` names `Compare: not applicable (no run ruled on)` and the `After:` check, and `ateam doctor --check` parity holds
