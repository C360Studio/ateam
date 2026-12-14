# Tasks: judge-yes-with-edits-799

## 1. Approval

- [ ] 1.1 Owner approves proposal.md and design.md at the digest `ateam state spec-queue` prints.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Judge contract: add `Ruling: Yes, with these edits` in the D1 ruling's wording (pairs only, writes nothing, stays open; on the coordinator's message checks the full diff against the pairs, then `Judged-by:` and hold removal, or a No naming the mismatch), and the later-round rule (D2) (premise: `.agents/contracts/judge.md:5` read-only scope, `:7` proposal writes, `:9` simplicity answer). Check: a test pins each clause; a mutant dropping it is detected.
- [ ] 2.2 Coordinate skill: on a yes-with-edits ruling keep the judge session open (capacity step 3), message the developer run to apply the pairs, then message the same judge to check; pass earlier rulings on the change in the judge's evidence, run `ateam state spec-check` in the developer's worktree before a proposal judge and send any `warning:` line naming the change back to the developer (premise: `.agents/skills/coordinate/SKILL.md:72,76,78`). Check: pinned by test.
- [ ] 2.3 Coordinator contract: only the completed approval counts as yes with edits, never toward the third-No stop (premise: `.agents/contracts/coordinator.md:7,9`). Check: pinned by test.
- [ ] 2.4 Developer contract: on the coordinator's message, apply exactly the ruling's quoted pairs in one commit naming the ruling, push and hand off `holding`; the existing judge-edit commit check is unchanged; hand off at the proposal hold only with no spec-check warning for the change (premise: `.agents/contracts/developer.md:11`). Check: pinned by test.
- [ ] 2.5 `docs/model-review.md` § Hold-my-beer mode (premise: `docs/model-review.md:158`): one paragraph on Yes, Yes with these edits, and No.
- [ ] 2.6 Tests in `internal/bootstrap/coordinator_test.go` citing the new Requirement; `task mutate:check`-style cp + SHA-256 mutants on the contract text, outcomes recorded.

## 3. Close

- [ ] 3.1 `task verify`, `ateam doctor --check`; archive this change.
