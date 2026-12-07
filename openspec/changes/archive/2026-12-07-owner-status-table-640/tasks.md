# Tasks: owner-status-table-640

## 1. Approval

- [x] 1.1 Owner approves the proposal: judged under hold-my-beer by codex (gpt-6-astra, medium) at sha256:0e4133b952f3, recommended D1–D6 (https://github.com/C360Studio/ateam/pull/715#issuecomment-7493496147).

## 2. Implementation

- [x] 2.1 D1–D4 in `.agents/skills/coordinate/SKILL.md` step 4 (premise: step 4 lays out a gate as Status, Decision needed, How to answer, Reference, and says nothing of a message's overall order or a status table). Accept: one paragraph names the four parts in order, the `| Issue | Run | PR | State |` table in merge order with merged rows kept until the milestone closes, and the State phrases; step 5 unchanged (D5).
- [x] 2.2 Add the paragraph's key phrases to `internal/bootstrap/coordinator_test.go`. Accept: the test passes and fails against the old skill text (mutation by `cp` + SHA-256). Done: restoring HEAD's skill text failed `TestInitShipsOwnerMessageRoutes` on all 4 new phrases (`detection`); SHA-256 matched after restore.
- [x] 2.3 `task verify` and `ateam doctor --check` green; evidence recorded here. Gate files: this change will touch none. Generated checks: not applicable, no code logic changes (text and a phrase-list test).
  Evidence at `88e3ff8`: `task verify` exit 0 on a clean tree (after `npm ci` in `ui/`); `ateam doctor --check` exit 0.

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
