# Tasks: judge-worktree-542

## 1. Approval

- [ ] 1.1 Owner (or a judge under hold-my-beer) approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Judge contract (premise: `.agents/contracts/judge.md:7` says to commit `Judged-by:` "on the change's branch" and names no checkout; its copy is the `judgeContract` const in `internal/bootstrap/templates.go`). Accept: both copies say a proposal judge works in the worktree its prompt names, answers "cannot decide" unless it is clean at the pull request's head, commits only `proposal.md` and `tasks.md`, and pushes, never forced, before its comment.
- [ ] 2.2 Coordinate skill, judge paragraph (premise: `.agents/skills/coordinate/SKILL.md:34` starts the judge "as in step 2", whose herdr app launch drops `env ATEAM_ROLE=review`; its copy is `internal/bootstrap/templates.go:429`). Accept: both copies start every judge with `ATEAM_ROLE=review` (herdr app `env ATEAM_ROLE=review`; herdr CLI keeps `--env ATEAM_ROLE=review`) and name a proposal judge's developer worktree in its prompt, as `--cwd` under the herdr app.
- [ ] 2.3 `docs/adoption.md` § review launch hosts: one clause that a coordinator's judge launch sets the same variable.
- [ ] 2.4 Literals in `TestInitShipsJudgeContract` (`internal/bootstrap/coordinator_test.go`); mutation of the skill template dropping `ATEAM_ROLE=review` shown as `detection`; `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` output in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
