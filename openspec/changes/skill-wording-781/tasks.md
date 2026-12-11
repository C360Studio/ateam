# Tasks: skill-wording-781

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md`. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Per decision 1, reword the nine canonical skills (premise: `.agents/skills/*/SKILL.md`, 366 lines at `302cba7`). Accept: every command, identifier, record field, error message and quoted decision present at `302cba7` is still present (checked by a word-level diff of backticked spans).
- [ ] 2.2 Reword the ponytail and preflight adopter templates (premise: `internal/bootstrap/templates.go` `canonicalSkillBodies`) and the aip review-pr body (premise: `internal/bootstrap/reviewrecord.go` `reviewPRSkillAIP`) to match 2.1. Accept: the same backticked-span check; `go test ./internal/bootstrap/...` green.
- [ ] 2.3 Update any test that asserts a changed sentence to the new literal, keeping its behavioural assertion. Accept: `task test:unit` green; each changed assertion named in the PR.
- [ ] 2.4 Per decision 2, write the per-skill decision table (old and new sentence) in the PR description.
- [ ] 2.5 Per decision 3, run `ateam init` in two disposable directories (plain and `review_record: aip`) and record that the skill bodies match, adapters resolve and `ateam doctor --check` passes. `task verify` green.

## 3. Close

- [ ] 3.1 After the approving review record, record the two pins and skill-file revisions on #781, and archive this change in a document-only commit.
