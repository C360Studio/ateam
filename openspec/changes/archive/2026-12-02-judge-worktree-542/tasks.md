# Tasks: judge-worktree-542

## 1. Approval

- [x] 1.1 Owner (or a judge under hold-my-beer) approves the proposal. Judged by judge-542-1796244791 (codex gpt-6-astra, high) at sha256:0d7cd6bbad7d; recorded in 9675dd9.

## 2. Implementation

- [x] 2.1 Judge contract (premise: `.agents/contracts/judge.md:7` says to commit `Judged-by:` "on the change's branch" and names no checkout; its copy is the `judgeContract` const in `internal/bootstrap/templates.go`). Accept: both copies say a proposal judge works in the worktree its prompt names, answers "cannot decide" unless it is clean at the pull request's head, writes the line and lifts the approval line there, confirms with `task spec:queue`, posts its ruling, and does not commit.
- [x] 2.2 Developer contract and its `developerContract` copy. Accept: on the coordinator's message after an approving proposal ruling, the claiming run commits exactly the judge's edits in one commit naming the judge run as author and linking its ruling, only once `task spec:check` passes (else stops and hands off), pushes without force, and never writes or changes them. Reconciled at the merge of `main` after #589 (#585): the developer-commits rule is #589's, so this change's developer sentence is dropped and `developer.md`/`review.go` equal `main`; the coordinate skill's resume message is #589's too.
- [x] 2.3 Coordinate skill, judge paragraph (premise: `.agents/skills/coordinate/SKILL.md:34` starts the judge "as in step 2", whose herdr app launch drops `env ATEAM_ROLE=review`; its copy is `internal/bootstrap/templates.go:429`). Accept: both copies start every judge with `ATEAM_ROLE=review` (herdr app `env ATEAM_ROLE=review`; herdr CLI keeps `--env ATEAM_ROLE=review`), name a proposal judge's developer worktree in its prompt and as `--cwd` under the herdr app, and on an approving proposal ruling tell the developer run to commit the judge's edits.
- [x] 2.4 `openspec/specs/harness/spec.md` herdr-app launch scenario per this change's delta; `docs/adoption.md` § review launch hosts: one clause that a coordinator's judge launch sets the same variable. The delta is applied to `openspec/specs/harness/spec.md` by the archive commit (3.1), as `openspec archive` does.
- [x] 2.5 Literals in `internal/bootstrap/coordinator_test.go` (judge, developer, skill and the herdr-app launch text); mutation of the skill template dropping the judge's `ATEAM_ROLE=review` shown as `detection`; `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` output in the handoff.

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
