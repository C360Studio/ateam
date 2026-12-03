# Tasks: draft-ready-order-599

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Developer contract (premise: `.agents/contracts/developer.md:17` tells the developer to wait with `gh pr checks <n> --watch --required` but says nothing about when to mark ready, so a push and a ready mark a second apart can leave the head with only draft-skipped runs; copy `developerContract` in `internal/bootstrap/review.go`). Accept: both copies say to mark ready only once `gh pr view <n> --json headRefOid` shows the pushed commit and `gh run list --commit <sha>` shows a run at it, and that, after the mark, when the run at the head completed with its jobs under their `(draft, skipped)` names and no queued, running or successful non-draft run at that head supersedes it, run `gh pr ready <n> --undo` then `gh pr ready <n>`, since re-running the draft-skipped run reuses its draft payload; missing required checks alone do not trigger this recovery (wait for an active run and handle other missing-check cases as the contract already says).
- [ ] 2.2 `.agents/protocol.md:42` (the *CI on a draft is deferred* bullet): one sentence naming the ordering and the recovery and linking the developer contract.
- [ ] 2.3 Literals in `internal/bootstrap/coordinator_test.go`; mutation removing the new sentence from `developerContract` shown as `detection`; `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` output in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
