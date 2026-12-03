## MODIFIED Requirements

### Requirement: Milestone-scoped next issue

`ateam state next --milestone <value>` SHALL apply the next-issue rules, whatever any `After:` line says, to the open milestone titled `<value>`, compared case-insensitively, or else to the one whose title starts with `<value>` and a space. When none or several match, it SHALL name no issue and exit 1. It SHALL name nothing, with the reason `milestone has no order`, when that milestone has open issues and no `Order:` line. Any argument `next` does not define SHALL exit 2 with usage on stderr.

#### Scenario: A named milestone is walked on its own

- **WHEN** two ordered milestones A and B leave the order ambiguous and `ateam state next --milestone b` runs
- **THEN** it names B's first startable issue, matching the title case-insensitively, and exits 0

#### Scenario: A named milestone without an order

- **WHEN** milestone B has open issues and no `Order:` line and `ateam state next --milestone B` runs
- **THEN** it prints `next: none (milestone has no order)`, names no issue, and exits 0

#### Scenario: An unknown argument fails

- **WHEN** `ateam state next --bogus` or `ateam state next extra` runs
- **THEN** it exits 2 with usage on stderr and prints no next issue, while `--help` prints usage and exits 0

#### Scenario: A unique title prefix resolves

- **WHEN** the open milestones are `v0.4.13 Review` and `v0.4.1 fixes` and `ateam state next --milestone v0.4.13` runs
- **THEN** it prints `milestone: v0.4.13 Review` and walks that milestone, and `--milestone v0.4.1` resolves to `v0.4.1 fixes` only

#### Scenario: An unknown milestone is an error

- **WHEN** no open milestone's title is `nope` or starts with `nope ` and `ateam state next --milestone nope` runs
- **THEN** it prints `next: none (no such milestone: nope)` and exits 1

#### Scenario: An ambiguous prefix is an error

- **WHEN** the open milestones are `v1 a` and `v1 b` and `ateam state next --milestone v1` runs
- **THEN** it prints a reason starting `ambiguous milestone: v1` that names both titles, and exits 1

#### Scenario: An open milestone with no open issue

- **WHEN** the synced open-milestones list holds `A` and no open issue is in `A`, and `ateam state next --milestone A` runs
- **THEN** it prints `next: none (no open issue in milestone)` and exits 0
