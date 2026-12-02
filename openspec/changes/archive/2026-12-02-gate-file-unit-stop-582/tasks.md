# Tasks: gate-file-unit-stop-582

## 1. Approval

- [x] 1.1 Owner (or a judge under hold-my-beer) approves the proposal.

## 2. Implementation

- [x] 2.1 Coordinator contract (premise: `.agents/contracts/coordinator.md:9` says a gate-file change still stops for the owner, and its last sentence lists "a unit touches a gate file" among the reasons to end the run; its copy is `internal/bootstrap/templates.go:372`). Accept: both copies say a gate-file change stops only its unit, for the owner's proposal approval and later `gate-change-approved` in the developer run that claimed it, while the coordinator keeps routing the other units; the end-the-run sentence keeps its other three reasons unchanged.
- [x] 2.2 Literals in `TestInitShipsJudgeContract` (`internal/bootstrap/coordinator_test.go:111,115`); mutation of the template string shown as `detection`; `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` output in the handoff.
  Evidence at `c115bd5`: `task verify` exit 0; `ateam doctor --check` exit 0; `ateam bench --selftest` exit 0. Mutation (`task mutate:check`, overlay on `internal/bootstrap/templates.go`, `TestInitShipsJudgeContract`): restoring `a unit touches a gate file, ` to the end-the-run sentence → `detection`; dropping `, while you keep routing the other units` → `detection`. No spec delta (`skip_specs: true`).

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
