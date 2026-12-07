# Tasks: owner-status-table-640

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1–D4 in `.agents/skills/coordinate/SKILL.md` step 4 (premise: step 4 lays out a gate as Status, Decision needed, How to answer, Reference, and says nothing of a message's overall order or a status table). Accept: one paragraph names the four parts in order, the `| Issue | Run | PR | State |` table in merge order with merged rows kept until the milestone closes, and the State phrases; step 5 unchanged (D5).
- [ ] 2.2 Add the paragraph's key phrases to `internal/bootstrap/coordinator_test.go`. Accept: the test passes and fails against the old skill text (mutation by `cp` + SHA-256).
- [ ] 2.3 `task verify` and `ateam doctor --check` green; evidence recorded here. Gate files: this change will touch none. Generated checks: not applicable, no code logic changes (text and a phrase-list test).

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
