## ADDED Requirements

### Requirement: Judge approval with edits and later judge rounds

Under hold-my-beer, the shipped judge contract SHALL let a proposal judge approve with its own replacement wording when the design is correct and simplest, applying it before writing `Judged-by:` at the resulting digest. A later judge on the same change SHALL rule on the edit. The coordinator SHALL start no proposal judge while `spec-check` warns about the change.

#### Scenario: Init ships the yes-with-edits answer

- **WHEN** `ateam init` runs in an empty directory
- **THEN** `.agents/contracts/judge.md` offers `Ruling: Yes, with these edits` only when the design is correct and simplest and every change is quoted old and new text in the change's own directory
- **AND** tells the judge to apply those edits, then write `Judged-by:` at the digest `ateam state spec-queue` prints and remove the hold, leaving all of it uncommitted

#### Scenario: Init ships the edit checks

- **WHEN** `ateam init` runs in an empty directory
- **THEN** `.agents/skills/coordinate/SKILL.md` and `.agents/contracts/developer.md` allow, besides the `Judged-by:` line and the hold removal, only each replacement the ruling quotes
- **AND** `.agents/contracts/coordinator.md` counts a yes with edits as an approval, not toward the third-No stop

#### Scenario: Init ships the later-round rule

- **WHEN** `ateam init` runs in an empty directory
- **THEN** `.agents/contracts/judge.md` tells a judge whose evidence names earlier rulings on the change to check that each change they named was made
- **AND** to block on a new point only when the edit introduced it or a real input reaches it, listing any other as non-blocking

#### Scenario: Init ships the mechanical check before a judge

- **WHEN** `ateam init` runs in an empty directory
- **THEN** `.agents/skills/coordinate/SKILL.md` runs `ateam state spec-check` in the developer's worktree before starting a proposal judge and sends a `warning:` line naming the change back to the developer, starting no judge
- **AND** `.agents/contracts/developer.md` hands off at the proposal hold only once `ateam state spec-check` prints no warning for the change
