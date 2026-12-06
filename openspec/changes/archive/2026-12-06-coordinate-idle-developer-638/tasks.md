# Tasks: coordinate-idle-developer-638

## 1. Approval

- [x] 1.1 Owner approves the proposal (D1 foreground CI wait, D2 idle-run check before reporting idle, D3 no timer).

## 2. Implementation

- [x] 2.1 D1 in `.agents/contracts/developer.md` (premise: the ready-for-review paragraph says "wait for it with `gh pr checks <n> --watch --required`" without saying foreground) and its copy in `internal/bootstrap/review.go` (where `developerContract` lives; `templates.go` only maps it). Accept: the paragraph says to wait in the foreground, rerun after a timeout, and never end a turn on a background watcher; parity green.
- [x] 2.2 D2 and D3 in `.agents/skills/coordinate/SKILL.md` § 2 after "Do not queue fallback wake-ups" and its template copy. Accept: the check names `hc ls --label role=developer`, `status` `done`, no handoff newer than the last message, one nudge, then the owner; the fallback sentence stays.
- [x] 2.3 Add the D1 and D2 phrases to the phrase lists in `internal/bootstrap/coordinator_test.go`. Accept: test passes and fails against the old template text (mutation by `cp` + SHA-256). Done: restoring HEAD's `templates.go` failed the test on both D2 phrases, restoring HEAD's `review.go` failed it on the D1 phrase (`detection` both; SHA-256 matched after restore).
- [x] 2.4 `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; evidence recorded here. Done at e9f764b: `task verify` exit 0 on a clean tree; `ateam doctor --check` exit 0; `ateam bench --selftest` is absent on this base (`ateam: unknown command "bench"`, no `bench:selftest` task), so not run. Gate files: this change will touch none. Generated checks: not applicable, no code logic changes (text and a phrase-list test).

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
