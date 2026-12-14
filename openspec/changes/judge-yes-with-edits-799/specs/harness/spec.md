## ADDED Requirements

### Requirement: Judge approval with edits and later judge rounds

Under hold-my-beer, the shipped contracts SHALL let a proposal judge answer yes with exact replacement wording when the design is correct and simplest; the developer applies it and the same judge checks the diff before writing `Judged-by:` at the resulting digest. A later judge on the same change SHALL rule on the edit. The coordinator SHALL start no proposal judge while `spec-check` warns about the change.

#### Scenario: Init ships the yes-with-edits answer

- **WHEN** `ateam init` runs in an empty directory
- **THEN** `.agents/contracts/judge.md` offers `Ruling: Yes, with these edits` only when the design is correct and simplest and every change is an exact old/new pair in the change's own documents, and the judge writes nothing then
- **AND** tells the same judge, once the developer has applied the pairs, to check the full diff against them before writing `Judged-by:` and removing the hold, and to answer No naming any mismatch

#### Scenario: Init ships the edit checks

- **WHEN** `ateam init` runs in an empty directory
- **THEN** `.agents/skills/coordinate/SKILL.md` keeps that judge session open, messages the developer run to apply the pairs, then asks the same judge to check
- **AND** `.agents/contracts/developer.md` applies exactly the quoted pairs in one commit and hands off `holding`
- **AND** `.agents/contracts/coordinator.md` counts only the completed approval as yes with edits, never as a No

#### Scenario: Init ships the later-round rule

- **WHEN** `ateam init` runs in an empty directory
- **THEN** `.agents/contracts/judge.md` tells a judge whose evidence names earlier rulings on the change to check that each change they named was made
- **AND** to block on a new point only when the edit introduced it or a real input reaches it, listing any other as non-blocking

#### Scenario: Init ships the mechanical check before a judge

- **WHEN** `ateam init` runs in an empty directory
- **THEN** `.agents/skills/coordinate/SKILL.md` runs `ateam state spec-check` in the developer's worktree before starting a proposal judge and sends a `warning:` line naming the change back to the developer, starting no judge
- **AND** `.agents/contracts/developer.md` hands off at the proposal hold only once `ateam state spec-check` prints no warning for the change
