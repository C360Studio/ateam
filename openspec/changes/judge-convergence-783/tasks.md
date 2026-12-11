# Tasks: judge-convergence-783

## 1. Approval

- [x] 1.1 Owner approves the proposal. Approved under hold-my-beer by judge codex (gpt-6.2-astra, medium), run judge-783-1797026740, PR #796 comment 7636406796, committed in 47c20c2.

## 2. Implementation

- [x] 2.1 D1, D2: the coordinator contract picks the third-rejection judge by the architect's rule with an owner stop when no model qualifies, and stops a fourth or later rejection for the owner, never a judge (premises: `.agents/contracts/coordinator.md:7`, `:9`). Accept: new pin in `internal/bootstrap/coordinator_test.go` passes.
- [x] 2.2 D1, D2, D4: the coordinate skill applies the same model rule before `ateam review compare`, starts no judge past the third rejection, requests the next round with the `--reviewer-session` line, and after an outside read requests it only once the revised proposal is approved and the developer has made the changes (premises: `.agents/skills/coordinate/SKILL.md:72`, `:74`, `:48`, `:50`). Accept: pin passes.
- [x] 2.3 D3, OQ1: the judge contract's third-rejection paragraph asks whether the disputed mechanism needs to exist and may rule its cut, and writes `review-rounds-continue: 3` in an outside-read ruling, in the ruled wording of design.md OQ1 (premises: `.agents/contracts/judge.md:9`, `:13`). Accept: pin passes; `ateam doctor --check` green.
- [x] 2.4 Docs, OQ2: `docs/model-review.md:165`, `:168`; `docs/adr/0003-roles-and-routes.md:3` (amendment), `:39`, `:43` (one clause each, design.md OQ2); `docs/daily-use.md:102-103`, one clause each. Accept: `task verify`.
- [x] 2.5 Spec delta applied at close; pin test cites it; a mutation removing the fourth-rejection stop (cp + SHA-256, non-Go file) gives `detection`. Generated checks: not needed (fixed text, no input grammar). `task verify` and `ateam doctor --check` green; evidence recorded here. Gate files: none (`scripts/gate-files.sh` lists none of the paths above).
  Evidence: pin `TestInitShipsThirdRejectionJudge` (`internal/bootstrap/coordinator_test.go`); the #639 pin in `TestInitShipsJudgeContract` moves from "request a fresh review" to the new wording. Mutation: removing "A pull request gets one judged continuation: a fourth or later `Verdict: REQUEST CHANGES` on one pull request stops for the owner, never a judge." from `.agents/contracts/coordinator.md` (cp + SHA-256 restore, checksum `fdcbbd1e…` matched) failed the pin at `coordinator_test.go:303` (`detection`); restored, it passes. The spec delta is applied at close (3.1), as #759 did. `task verify` and `ateam doctor --check` results are in the PR description.

## 2a. Round 1 (PR #796 comment 7636700124, REQUEST CHANGES)

- [x] 2a.1 Finding 1: `coordinate/SKILL.md:50` says only a read the third-rejection judge ordered carries its continuation; an owner-picked read (third rejection with no judge, or fourth or later) needs the owner's `review-rounds-continue:` line for the current count. Accept: pin in `TestInitShipsThirdRejectionJudge`; mutation restoring the old "already wrote" clause gives `detection` (cp + SHA-256 restore matched).
- [x] 2a.2 Finding 2: `coordinate/SKILL.md:74` hands the `--reviewer-session` line from the reviewer's notify to both ruling branches ("In either branch") and states the `record is at the head` fresh-launch fallback (`cmd/ateam/reviewlaunch.go:379-380`, `openspec/specs/model-review/spec.md:304`); `judge.md:13` reads "a reviewer still re-reviews"; `docs/model-review.md:168` names the fallback. D4 as approved scopes reuse to a round covering `<record-sha>..<head>`, so no revised ruling is needed. Accept: pins pass; mutation confining the line to the Otherwise branch gives `detection`.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
