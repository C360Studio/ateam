# Proposal: judge-yes-with-edits-799
Approved-by:
Judged-by: codex (gpt-6.3-astra, medium) sha256:4f1cfa793b7d

## Track

`design`: adds a spec Requirement to `harness`. No gate file: the change edits `.agents/contracts/` (judge, coordinator, developer), `.agents/skills/coordinate/SKILL.md`, `docs/model-review.md` and `internal/bootstrap/coordinator_test.go`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- When a judge finds a proposal's design correct and simplest and every change it wants is exact replacement wording, it answers yes with those edits and stays open; the developer makes exactly those edits, and the same judge then checks the whole diff against them and approves at the new digest, with no fresh judge reading the change again. Any difference leaves the proposal unapproved.
- When a judge rules on a change that earlier judges already rejected, it first checks that each change they asked for was made; a new point stops the proposal only when the edit introduced it or a real input reaches it, and any other new point is listed without blocking.
- Before any judge starts on a proposal, the coordinator runs the spec check in the developer's worktree, and a warning about that change goes back to the developer instead of to a judge; the developer also hands off at the proposal hold only once the check prints no warning for its change.

## Why

#799: in one semengine milestone (ateam v0.6.5, hold-my-beer on) the proposal gate gave 19 No rulings, all with the replacement wording attached, and 5 pull requests reached two or three No rulings and stopped for the owner. Three of those No rulings called the design correct and asked only for wording or a line count the spec check had already warned about. Each still cost a full judge round, and fresh judges raised points earlier rounds had not, so rounds did not converge. Code review over the same pull requests did converge.

## What Changes

- `.agents/contracts/judge.md`: a third proposal answer, `Ruling: Yes, with these edits`, for a correct, simplest design whose every change is an exact old/new pair in the change's own documents; the judge writes nothing and stays open, then checks the developer's full diff against the pairs before writing `Judged-by:` at the resulting digest and removing the hold, uncommitted as today; a mismatch is a No naming it (design D1). A later round rules on the edit (D2).
- `.agents/skills/coordinate/SKILL.md`: keep that judge session open, message the developer to apply the pairs, then ask the same judge to check; the judge prompt names earlier rulings on the change; spec-check runs before a proposal judge starts (D3). The existing pre/post diff check is unchanged.
- `.agents/contracts/coordinator.md`: only the completed approval counts as yes with edits; it is not a No.
- `.agents/contracts/developer.md`: on that message, apply exactly the quoted pairs in one commit, push and hand off `holding`; hand off at the proposal hold only with a warning-free spec check for the change.
- `docs/model-review.md` § Hold-my-beer mode: one paragraph on the three answers.
- `openspec/specs/harness/spec.md`: one ADDED Requirement whose scenarios pin the shipped contract text.

## Non-goals

- A lower correctness bar, a change to the three-No cap, review records, or the owner-approval path.
- Any Go change to `spec-check`, `spec-queue` or digest computation: warnings stay warnings.
- Edits outside the change's `openspec/changes/<id>/` directory, or edits that need the developer's judgment: those stay a No.

## Definition of Done

`task verify` passes. `TestInitShipsJudgeContract` (or a sibling) pins the new contract and skill text, and a mutant dropping each pinned clause is detected. `ateam doctor --check` passes.
