## MODIFIED Requirements

### Requirement: Review record run and the Claude review-pr adapter

The merge check and the `ateam/review-record` status SHALL treat agent instruction files as code: `AGENTS.md` or `CLAUDE.md` at any depth, `.agents/protocol.md`, `.agents/rules-index.md`, and paths under `.claude/agents/`, `.agents/contracts/`, `.agents/skills/` or `.claude/skills/`. When the review policy exists, the merge check SHALL fail unless the chosen record's `reviewed-by:` run names the description's `reviewed-by:` model and effort, and SHALL fail a chosen record naming no run.

#### Scenario: Claude adapter edit is code

- **WHEN** a pull request changes only `.claude/skills/review-pr/SKILL.md`
- **THEN** the merge check names it a code file and requires a review record on GitHub and Gitea

#### Scenario: Instruction file edit is code

- **WHEN** a pull request changes only `AGENTS.md`, `docs/sub/AGENTS.md`, `CLAUDE.md`, `.agents/protocol.md`, `.agents/rules-index.md` or `.agents/skills/handoff/SKILL.md`
- **THEN** the merge check names it a code file and requires a review record on GitHub and Gitea

#### Scenario: Instruction edit after the record

- **WHEN** a non-merge commit after the approving record changes only `AGENTS.md`
- **THEN** the merge check does not keep the record and `ateam/review-record` on the head stays `pending`

#### Scenario: Other documents stay documents

- **WHEN** a pull request changes only `docs/daily-use.md`, `.agents/README.md`, `README.md` or `openspec/config.yaml`
- **THEN** the merge check treats it as documents only and requires no review lines

#### Scenario: Record run differs from the description

- **WHEN** the policy exists, the description says `reviewed-by: codex (gpt-6-astra, high)` and the record at the head says `reviewed-by: codex (gpt-5.4, low)`
- **THEN** the merge check fails naming both runs on GitHub and Gitea

#### Scenario: Record names no run

- **WHEN** the policy exists and the chosen record is `reviewed-by: codex` with no group, or only the review heading
- **THEN** the merge check fails naming the run the record must carry

#### Scenario: Matching record passes

- **WHEN** the record says `reviewed-by: codex (GPT-6 Astra, High)` and the description `reviewed-by: codex (gpt-6-astra, high)`
- **THEN** the run check passes
