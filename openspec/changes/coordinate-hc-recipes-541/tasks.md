# Tasks: coordinate-hc-recipes-541

## 1. Approval

- [ ] 1.1 Proposal approved (owner, or a judge under hold_my_beer). Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Coordinate skill step 2 and the judge launch (premise: `.agents/skills/coordinate/SKILL.md:18` names `hc run --bg` and `[notify]` with no flags, name, labels or `--outlive-parent`; `:34` the judge launch): D1 recipe, D3 literal notify and retry, both copies (`internal/bootstrap/templates.go` `"coordinate"`). Accept: both copies carry the recipe.
- [ ] 2.2 Coordinate skill step 4 (premise: `:28` "conversation link", the three approval routes, gate-file "link to the developer run"): D4 terminal name, D5 gate yes and refused arm routes, D6 digest rule, D3 sync after each owner answer.
- [ ] 2.3 Developer contract and `developerContract` (`internal/bootstrap/review.go`): D2: an action the host refuses ends in a handoff, never a retry; D5 the same for a refused arm.
- [ ] 2.4 review-pr skill and its templates (`templates.go` `"review-pr"`, `reviewrecord.go` `reviewPRSkillAIP` if it posts a comment): D7.
- [ ] 2.5 Shipped-text literals in `internal/bootstrap/coordinator_test.go` for each scenario in the delta; a non-destructive mutation of a template string shown as `detection`. `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
