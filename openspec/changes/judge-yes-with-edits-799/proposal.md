# Proposal: judge-yes-with-edits-799
Approved-by:

## Track

`design`: adds a spec Requirement to `harness`. No gate file: the change edits `.agents/contracts/` (judge, coordinator, developer), `.agents/skills/coordinate/SKILL.md`, `docs/model-review.md` and `internal/bootstrap/coordinator_test.go`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- When a judge finds a proposal's design correct and simplest and every change it wants is exact replacement wording, it answers yes with those edits and makes them itself; the proposal is approved at the new digest in that one ruling, with no second judge run, and the coordinator and developer check that the worktree changed only by those edits.
- When a judge rules on a change that earlier judges already rejected, it first checks that each change they asked for was made; a new point stops the proposal only when the edit introduced it or a real input reaches it, and any other new point is listed without blocking.
- Before any judge starts on a proposal, the coordinator runs the spec check in the developer's worktree, and a warning about that change goes back to the developer instead of to a judge; the developer also hands off at the proposal hold only once the check prints no warning for its change.

## Why

#799: in one semengine milestone (ateam v0.6.5, hold-my-beer on) the proposal gate gave 19 No rulings, all with the replacement wording attached, and 5 pull requests stopped for the owner at the third No. Three of those No rulings called the design correct and asked only for wording or a line count the spec check had already warned about. Each still cost a full judge round, and fresh judges raised points earlier rounds had not, so rounds did not converge. Code review over the same pull requests did converge.

## What Changes

- `.agents/contracts/judge.md`: a third proposal answer, `Ruling: Yes, with these edits`, for a correct, simplest design whose every change is quoted old and new text in the change's own documents; the judge applies them, then writes `Judged-by:` at the resulting digest and removes the hold, all uncommitted, as today (design D1). A later round rules on the edit (D2).
- `.agents/skills/coordinate/SKILL.md`: the pre-ruling diff check also allows each quoted replacement; the judge prompt names earlier rulings on the change; spec-check runs before a proposal judge starts (D3).
- `.agents/contracts/coordinator.md`: yes with edits is an approval and does not count toward the third-No stop.
- `.agents/contracts/developer.md`: the commit of the judge's edits also checks each quoted replacement; hand off at the proposal hold only with a warning-free spec check for the change.
- `docs/model-review.md` § Hold-my-beer mode: one paragraph on the three answers.
- `openspec/specs/harness/spec.md`: one ADDED Requirement whose scenarios pin the shipped contract text.

## Non-goals

- A lower correctness bar, a change to the three-No cap, review records, or the owner-approval path.
- Any Go change to `spec-check`, `spec-queue` or digest computation: warnings stay warnings.
- Edits outside the change's `openspec/changes/<id>/` directory, or edits that need the developer's judgment: those stay a No.

## Definition of Done

`task verify` passes. `TestInitShipsJudgeContract` (or a sibling) pins the new contract and skill text, and a mutant dropping each pinned clause is detected. `ateam doctor --check` passes.
