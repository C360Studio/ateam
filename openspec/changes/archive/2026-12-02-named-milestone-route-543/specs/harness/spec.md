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

`ateam init` SHALL ship a coordinator contract and `coordinate` skill that, when the owner names a milestone, run `ateam state next --milestone <title>` and route `milestone has no order` as a milestone-order gate that takes precedence over stopping when `next` names nothing. It SHALL ship a judge contract that writes `Compare: not applicable` only for a ruling on no implementing run, and that edits `After:` lines after an order edit only where its question and evidence establish the precedence.

#### Scenario: Init ships the missing-order gate

- **WHEN** `ateam init` runs in an empty directory
- **THEN** `.agents/contracts/coordinator.md` and `.agents/skills/coordinate/SKILL.md` step 1 both name `ateam state next --milestone`, the milestone-order gate and its precedence over the stop rule, say every other reason `next` names nothing still stops the run, and `ateam doctor --check` parity holds

#### Scenario: Init ships the bounded order repair

- **WHEN** `ateam init` runs in an empty directory
- **THEN** `.agents/contracts/judge.md` names `Compare: not applicable (no run ruled on)` for a ruling on no implementing run, a successful `ateam state sync` before reading `ateam state next` after an `Order:` edit, `After:` edits only where the question and its evidence establish the precedence, and "cannot decide" for an ordering they do not establish
