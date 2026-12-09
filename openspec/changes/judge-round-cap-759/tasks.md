# Tasks: judge-round-cap-759

## 1. Approval

- [x] 1.1 Owner approves the proposal. Approved under hold-my-beer by judge codex (gpt-6-astra, medium), PR #771 comment 7565411967, committed in 7f70850.

## 2. Implementation

- [x] 2.1 D1, D2: the coordinator contract adds the gate "a third judge ruling of No on one change" with its three options, and keeps it out of the hold-my-beer judge list (premises: `.agents/contracts/coordinator.md:7`, `:9`). Accept: new pin in `internal/bootstrap/coordinator_test.go` passes.
- [x] 2.2 D1, D3, D4: the coordinate skill counts No rulings per change before starting a judge, stops at the third for the owner with the rulings listed, starts the architect on an outside read as in step 3, and allows one judge per "one more round" (premises: `.agents/skills/coordinate/SKILL.md:48`, `:34`). Accept: pin passes.
- [x] 2.3 D3: the architect's *Round-limit read* also follows the judge limit and reads the rulings (premise: `.agents/contracts/architect.md:11`). Accept: pin passes; `ateam doctor --check` green.
- [x] 2.4 Docs: `docs/daily-use.md:102-103`, `docs/model-review.md:160`, `docs/adr/0003-roles-and-routes.md:25`, one clause each. Accept: `task verify`.
- [x] 2.5 Spec delta applied; pin test cites it; mutation removing the coordinator gate clause (cp + SHA-256, non-Go file) gives `detection`. Generated checks: not needed (fixed text, no input grammar). `task verify` and `ateam doctor --check` green; evidence recorded here.
  Evidence: pin `TestInitShipsJudgeRoundLimit` (`internal/bootstrap/coordinator_test.go`). Mutation: removing "a third judge ruling of No on one change" from the coordinator's gate list (cp + SHA-256 restore, checksum matched) failed the pin at `coordinator_test.go:220` (`detection`); restored, it passes. The spec delta is applied to `openspec/specs/harness/spec.md` at close (3.1), as #639 did. `task verify` and `ateam doctor --check` results are in the PR description.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
