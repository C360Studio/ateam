# Tasks: coordinate-hc-recipes-541

## 1. Approval

- [ ] 1.1 Proposal approved (owner, or a judge under hold_my_beer). Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Coordinate skill step 2 and the judge launch (premise: `.agents/skills/coordinate/SKILL.md:18` names `hc run --bg` and `[notify]` with no flags, name, labels or `--outlive-parent`; `:34` the judge launch): D1 recipe and lifecycle, D3 literal wake-up command; template `internal/bootstrap/templates.go:396`. Accept: both copies carry the recipe.
- [ ] 2.2 Coordinate skill steps 1 and 4 (premise: `:14` syncs once at start; `:28` "conversation link", three approval routes, gate-file "link to the developer run"): D4 sync after each owner answer and on an hc child note, D5 terminal name, D6 gate yes and refused-arm routes, D7 digest rule.
- [ ] 2.3 Developer contract (premise: `.agents/contracts/developer.md:9` handles only a refused `Approved-by:`; `:15` arm rule; template `internal/bootstrap/review.go:17`): D2 refused action, D3 send outcomes by exit code (no resend), D6 refused arm.
- [ ] 2.4 review-pr skill (premise: `.agents/skills/review-pr/SKILL.md:26`, template `templates.go:597`): D8.
- [ ] 2.5 D9 per the owner's ruling in `design.md` § Open Questions (premise: `SKILL.md:18` no-launch-tool path; #559 comment 7347803562 spike); its spec scenario added to the delta before approval. Accept: step 2 names the ruled agy recipe or route in both copies.
- [ ] 2.6 Shipped-text literals in `internal/bootstrap/coordinator_test.go` for each scenario in the delta; a non-destructive mutation of a template string shown as `detection`. `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
