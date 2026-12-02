# Tasks: judge-commit-585

## 1. Approval

- [x] 1.1 Owner (or a judge under hold-my-beer) approves the proposal.

## 2. Implementation

- [x] 2.1 Judge contract (premise: `.agents/contracts/judge.md:7` tells a proposal judge to commit its record "in the same commit on the change's branch"; its copy is the `judgeContract` const in `internal/bootstrap/templates.go`). Accept: both copies say the judge leaves its `Judged-by:` and OPEN-Q task edits uncommitted, quotes the line in its comment, and posts with `gh pr comment`/`gh issue comment` (Gitea: the API), never a connector tool.
- [x] 2.2 Developer contract (premise: `.agents/contracts/developer.md` says nothing about a judge's record; its copy is `developerContract` in `internal/bootstrap/review.go`). Accept: both copies say that on resuming from a judge's proposal ruling the developer checks the working tree changes only the `Judged-by:` line and the OPEN-Q task line, that the line matches the judge's comment, commits them in one commit naming the judge and linking the comment, and pushes; otherwise commits nothing and hands off naming the mismatch.
- [x] 2.3 Coordinate skill, `hold_my_beer` judge paragraph (premise: `.agents/skills/coordinate/SKILL.md:34` gives the judge prompt and "message the developer run to resume from it"; its copy is in `internal/bootstrap/templates.go`). Accept: both copies' judge prompt says to post with `gh`, and the resume message on a proposal ruling tells the developer to commit the judge's record.
- [x] 2.4 `docs/model-review.md` `hold_my_beer` *Record* bullet and the judge row of `docs/adr/0003-roles-and-routes.md`: the developer commits the judge's two edits.
- [x] 2.5 Reconcile with #542 (PR #588) per D3 if it merged first. Not needed at this head: #588 is open and its revised D1 already leaves the edits uncommitted; per the judge ruling, whichever merges second reconciles the shared judge and coordinate sentences.
- [x] 2.6 Literals in `internal/bootstrap/coordinator_test.go`; mutation removing the developer's commit sentence from `developerContract` shown as `detection`; `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` output in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
