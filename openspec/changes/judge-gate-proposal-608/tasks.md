# Tasks: judge-gate-proposal-608

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Developer contract (premise: `.agents/contracts/developer.md:21` asks the handoff to quote the line `scripts/gate-files.sh <pr>` printed, which at proposal time covers only the proposal's documents; copy `developerContract` in `internal/bootstrap/review.go`). Accept: both copies say a handoff at proposal approval names each gate file the change's `tasks.md` says it will change, or says it will touch none.
- [ ] 2.2 Coordinator contract (premise: `.agents/contracts/coordinator.md:9` stops a gate-file change for the owner's proposal approval but names no evidence for it at proposal time; copy `coordinatorContract` in `internal/bootstrap/templates.go`). Accept: both copies say to start no judge for a proposal whose developer handoff names a gate file it will touch or does not say whether it will.
- [ ] 2.3 Judge contract (premise: `.agents/contracts/judge.md:7` lists when a proposal judge answers "cannot decide"; copy `judgeContract` in `internal/bootstrap/templates.go`). Accept: both copies add "cannot decide" when the change's `tasks.md` names a path `scripts/gate-files.sh` matches.
- [ ] 2.4 `docs/model-review.md:160`: a gate-file change's proposal approval stays the owner's.
- [ ] 2.5 Literals in `internal/bootstrap/coordinator_test.go`; mutation removing the coordinator sentence from `coordinatorContract` shown as `detection`; `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` output in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
