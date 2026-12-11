# Tasks: judge-convergence-783

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1, D2: the coordinator contract picks the third-rejection judge by the architect's rule with an owner stop when no model qualifies, and stops a fourth or later rejection for the owner, never a judge (premises: `.agents/contracts/coordinator.md:7`, `:9`). Accept: new pin in `internal/bootstrap/coordinator_test.go` passes.
- [ ] 2.2 D1, D2, D4: the coordinate skill applies the same model rule before `ateam review compare`, starts no judge past the third rejection, requests the next round with the `--reviewer-session` line, and after an outside read requests it only once the revised proposal is approved and the developer has made the changes (premises: `.agents/skills/coordinate/SKILL.md:72`, `:74`, `:48`, `:50`). Accept: pin passes.
- [ ] 2.3 D3, OQ1: the judge contract's third-rejection paragraph asks whether the disputed mechanism needs to exist and may rule its cut, and writes `review-rounds-continue: 3` in an outside-read ruling, in the ruled wording of design.md OQ1 (premises: `.agents/contracts/judge.md:9`, `:13`). Accept: pin passes; `ateam doctor --check` green.
- [ ] 2.4 Docs, OQ2: `docs/model-review.md:165`, `:168`; `docs/adr/0003-roles-and-routes.md:3` (amendment), `:39`, `:43` (one clause each, design.md OQ2); `docs/daily-use.md:102-103`, one clause each. Accept: `task verify`.
- [ ] 2.5 Spec delta applied at close; pin test cites it; a mutation removing the fourth-rejection stop (cp + SHA-256, non-Go file) gives `detection`. Generated checks: not needed (fixed text, no input grammar). `task verify` and `ateam doctor --check` green; evidence recorded here. Gate files: none (`scripts/gate-files.sh` lists none of the paths above).

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
