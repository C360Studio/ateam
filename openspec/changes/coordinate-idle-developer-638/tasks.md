# Tasks: coordinate-idle-developer-638

## 1. Approval

- [ ] 1.1 Owner approves the proposal (D1 foreground CI wait, D2 idle-run check before reporting idle, D3 no timer). Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1 in `.agents/contracts/developer.md` (premise: the ready-for-review paragraph says "wait for it with `gh pr checks <n> --watch --required`" without saying foreground) and its copy in `internal/bootstrap/templates.go`. Accept: the paragraph says to wait in the foreground, rerun after a timeout, and never end a turn on a background watcher; parity green.
- [ ] 2.2 D2 and D3 in `.agents/skills/coordinate/SKILL.md` § 2 after "Do not queue fallback wake-ups" and its template copy. Accept: the check names `hc ls --label role=developer`, `status` `done`, no handoff newer than the last message, one nudge, then the owner; the fallback sentence stays.
- [ ] 2.3 Add the D1 and D2 phrases to the phrase lists in `internal/bootstrap/coordinator_test.go`. Accept: test passes and fails against the old template text (mutation by `cp` + SHA-256).
- [ ] 2.4 `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; evidence recorded here. Gate files: this change will touch none. Generated checks: not applicable, no code logic changes (text and a phrase-list test).

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
