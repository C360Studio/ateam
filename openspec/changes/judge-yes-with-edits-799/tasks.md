# Tasks: judge-yes-with-edits-799

## 1. Approval

- [ ] 1.1 Owner approves proposal.md and design.md at the digest `ateam state spec-queue` prints.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Judge contract: add `Ruling: Yes, with these edits`, its conditions, the judge applying each quoted old/new pair in the change's directory before writing `Judged-by:` at the resulting digest, and the later-round rule (premise: `.agents/contracts/judge.md:5` read-only scope, `:7` proposal writes, `:9` simplicity answer). Check: a test pins each clause; a mutant dropping it is detected.
- [ ] 2.2 Coordinate skill: allow the quoted replacements in the pre-ruling diff check, pass earlier rulings on the change in the judge's evidence, run `ateam state spec-check` in the developer's worktree before a proposal judge and send any `warning:` line naming the change back to the developer (premise: `.agents/skills/coordinate/SKILL.md:72,76,78`). Check: pinned by test.
- [ ] 2.3 Coordinator contract: yes with edits is an approval and is not counted toward the third-No stop (premise: `.agents/contracts/coordinator.md:7,9`). Check: pinned by test.
- [ ] 2.4 Developer contract: the judge-edit commit check allows each quoted replacement; hand off at the proposal hold only with no spec-check warning for the change (premise: `.agents/contracts/developer.md:11`). Check: pinned by test.
- [ ] 2.5 `docs/model-review.md` § Hold-my-beer mode (premise: `docs/model-review.md:158`): one paragraph on Yes, Yes with these edits, and No.
- [ ] 2.6 Tests in `internal/bootstrap/coordinator_test.go` citing the new Requirement; `task mutate:check`-style cp + SHA-256 mutants on the contract text, outcomes recorded.

## 3. Close

- [ ] 3.1 `task verify`, `ateam doctor --check`; archive this change.
