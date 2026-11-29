## ADDED Requirements

### Requirement: Review record run and the Claude review-pr adapter

The merge check SHALL classify a path under `.claude/skills/review-pr/` as code, as it does `.agents/skills/review-pr/`. When the review policy exists, the merge check SHALL fail unless the chosen review record's `reviewed-by:` run names the same model and effort as the pull request description's `reviewed-by:` run, and SHALL fail a chosen record that names no run.

#### Scenario: Claude adapter edit is code

- **WHEN** a pull request changes only `.claude/skills/review-pr/SKILL.md`
- **THEN** the merge check names it a code file and requires a review record on GitHub and Gitea

#### Scenario: Record run differs from the description

- **WHEN** the policy exists, the description says `reviewed-by: codex (gpt-6-astra, high)` and the record at the head says `reviewed-by: codex (gpt-5.4, low)`
- **THEN** the merge check fails naming both runs on GitHub and Gitea

#### Scenario: Record names no run

- **WHEN** the policy exists and the chosen record is `reviewed-by: codex` with no group, or only the review heading
- **THEN** the merge check fails naming the run the record must carry

#### Scenario: Matching record passes

- **WHEN** the record says `reviewed-by: codex (GPT-6 Astra, High)` and the description `reviewed-by: codex (gpt-6-astra, high)`
- **THEN** the run check passes
