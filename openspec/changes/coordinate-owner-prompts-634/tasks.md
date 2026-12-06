# Tasks: coordinate-owner-prompts-634

## 1. Approval

- [ ] 1.1 Owner approves the proposal (D1 action-first layout, D2 queue-check once per run, D3 issue-and-terminal naming). Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1 and D3 in `.agents/skills/coordinate/SKILL.md` § 4 (premise: `SKILL.md:28` lists link, PR, question, digest, track, owed actions and three approval routes in that order) and its copy in `internal/bootstrap/templates.go`. Accept: § 4 names the order status, decision, answer line, alternatives line, reference block; every item it lists today still appears; parity green.
- [ ] 2.2 D2 in `SKILL.md:12` ("Queue-check findings go into the owner message in step 4, unchanged") and `.agents/contracts/coordinator.md:7` ("Report `ateam state queue-check` findings to the owner"), with template copies. Accept: both say full on the first message and on change, coordinated-milestone findings always in full, others one count line.
- [ ] 2.3 D3 in `SKILL.md:38` `Merge order:` form and template; update the phrase in `internal/bootstrap/coordinator_test.go:405`. Accept: test passes with the new phrase and fails against the old template text (mutation by `cp` + SHA-256).
- [ ] 2.4 `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; evidence recorded here. Gate files: this change will touch none. Generated checks: not applicable, no code logic changes (text and a phrase-list test).

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
