# Tasks: shipped-skill-parity-614

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1: `internal/bootstrap/templates.go` `"handoff"` and `"pickup"` bodies equal `.agents/skills/handoff/SKILL.md` and `.agents/skills/pickup/SKILL.md`; the repository copies say "GitHub/Gitea". Accept: a fresh `ateam init` writes both files byte-equal to the repository's.
- [ ] 2.2 D2: `defaultAgentsMD` gains the "Never cut:" sentence and *Four inline workflow gates*, adopter-generic. Accept: shipped `AGENTS.md` stays under 24,000 bytes and `CheckParity` on a fresh init is clean.
- [ ] 2.3 Extend the shipped == repository test (`internal/bootstrap/coordinator_test.go` pattern) to `handoff` and `pickup`, with a comment listing the files that are richer in the repository on purpose; pin "Never cut:" and the gates heading in shipped `AGENTS.md`. Accept: `task mutate:check` removing the `dir` sentence from the shipped `handoff` body reports `detection`.
- [ ] 2.4 `task verify`, `ateam doctor --check` green. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
