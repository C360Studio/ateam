# Tasks: prepare-readiness-601

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 `.agents/skills/prepare/SKILL.md` § 5 last instruction and its copy at `internal/bootstrap/templates.go:621`. Accept: `/coordinate` is announced only when `main` CI is green, no `queue-check` finding names a prepared milestone or its issues, every prepared milestone's `next --milestone` names an issue, and `ateam state next` reports no ambiguous or cyclic order; otherwise each remaining blocker is reported.
- [ ] 2.2 `internal/bootstrap/prepare_test.go`: assert the qualification literal. Mutation: drop it from both copies (overlay for `templates.go`, `cp` + SHA-256 for `SKILL.md`) and expect the literal assertion to fail; report the outcome.
- [ ] 2.3 `task verify`, `ateam doctor --check` green. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
