# Tasks: judge-yes-with-edits-799

## 1. Approval

- [x] 1.1 Owner approves proposal.md and design.md at the digest `ateam state spec-queue` prints.
  Judged under hold-my-beer at sha256:4f1cfa793b7d by codex (gpt-6.3-astra, medium): https://github.com/C360Studio/ateam/pull/802#issuecomment-7698948858.

## 2. Implementation

- [x] 2.1 Judge contract: add `Ruling: Yes, with these edits` in the D1 ruling's wording (pairs only, writes nothing, stays open; on the coordinator's message checks the full diff against the pairs, then `Judged-by:` and hold removal, or a No naming the mismatch), and the later-round rule (D2) (premise: `.agents/contracts/judge.md:5` read-only scope, `:7` proposal writes, `:9` simplicity answer). Check: a test pins each clause; a mutant dropping it is detected.
- [x] 2.2 Coordinate skill: on a yes-with-edits ruling keep the judge session open (capacity step 3), message the developer run to apply the pairs, then message the same judge to check; pass earlier rulings on the change in the judge's evidence, run `ateam state spec-check` in the developer's worktree before a proposal judge and send any `warning:` line naming the change back to the developer (premise: `.agents/skills/coordinate/SKILL.md:72,76,78`). Check: pinned by test.
- [x] 2.3 Coordinator contract: only the completed approval counts as yes with edits, never toward the third-No stop (premise: `.agents/contracts/coordinator.md:7,9`). Check: pinned by test.
- [x] 2.4 Developer contract: on the coordinator's message, apply exactly the ruling's quoted pairs in one commit naming the ruling, push and hand off `holding`; the existing judge-edit commit check is unchanged; hand off at the proposal hold only with no spec-check warning for the change (premise: `.agents/contracts/developer.md:11`). Check: pinned by test.
- [x] 2.5 `docs/model-review.md` § Hold-my-beer mode (premise: `docs/model-review.md:158`): one paragraph on Yes, Yes with these edits, and No.
- [x] 2.6 Tests in `internal/bootstrap/coordinator_test.go` citing the new Requirement; `task mutate:check`-style cp + SHA-256 mutants on the contract text, outcomes recorded.
  Evidence: `TestInitShipsJudgeYesWithEdits`. cp + SHA-256 mutants, each restored with a matching hash: judge.md later-round clause cut, coordinate skill spec-check clause replaced, developer.md hand-off rule weakened, coordinator.md counting rule inverted; each failed the test with `shipped <file> lacks <clause>`: detection (4/4).

## 3. Review round 1 (REQUEST CHANGES, https://github.com/C360Studio/ateam/pull/802#issuecomment-7699267434)

- [x] 3.1 Qualify the judge's simplicity veto for the D2 later-round exception (premise: `.agents/contracts/judge.md:9`), and the Requirement "Judge approvals under the hold-my-beer opt-in" and its "Init ships the simplicity question" scenario by a MODIFIED delta rebuilt from `origin/main` (579e7ef). Check: `TestInitShipsJudgeContract` pins the qualification beside the veto; `TestInitShipsJudgeLaterRoundCases` walks one example through first round, unchanged unreachable later point, edit-introduced point and reachable failure.
- [x] 3.2 Pin the yes-with-edits success path: staying open across the edit, and on a match writing `Judged-by:` at the resulting digest and removing the hold (premise: `.agents/contracts/judge.md:11`). Check: cp + SHA-256 mutants on `judge.md`, each restored with a matching hash, run with `go test ./internal/bootstrap -run TestInitShipsJudge`: success clause replaced by "When it matches, do nothing" (the reviewer's survivor), stay-open clause cut, Judged-by/hold removal cut, veto qualification cut, later-round block rule inverted: detection (5/5).
- [x] 3.3 Non-blocking: proposal Why now says the five stops came at two or three Nos. The approved digest changed (spec delta and proposal), so the proposal needs re-approval at the digest `ateam state spec-queue` prints.

## 4. Close

- [ ] 4.1 `task verify`, `ateam doctor --check`; archive this change.
