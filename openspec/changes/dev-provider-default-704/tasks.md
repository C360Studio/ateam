# Tasks: dev-provider-default-704

## 1. Approval

- [x] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 D1: one sentence in `.agents/skills/coordinate/SKILL.md` § 2 after "Use the developer's default route (ADR 0003: ...)": the run uses your own provider unless the owner names another, and when it does you say so in one line of your owner message. Accept: `ateam doctor --check` and `TestEmbeddedTemplatesShip` pass.
- [x] 2.2 D2: one sentence ending the `model_tiers` paragraph of `docs/model-review.md` *Upgrade and troubleshooting*: entry order within a tier is the order `ateam review request` offers reviewers, so a team that prefers one puts it first; doctor ignores the order.
- [x] 2.3 D2: `reordered` subtest in `TestCheckReferenceTiers` (premise: `compareTiers` reads `tierIndex`, a map). Accept: passes; a mutant comparing each entry's index with the reference's gives `detection`. Generated checks: not needed (one permutation exercises the only order-dependent path a mutant could add).
- [x] 2.4 `task verify` and `ateam doctor --check` green; evidence recorded here.
  Evidence at 2a77e76: `task verify` exit 0 on a clean tree (after `npm ci` in `ui/`); `ateam doctor --check` exit 0. Mutation (`tierIndex` stores `<tier>#<index>` and `compareTiers` accepts only the reference's index): `task mutate:check -- -pkg ./internal/bootstrap -test TestCheckReferenceTiers -file internal/bootstrap/modeltiers.go -mutant <m> -expect-text 'want no warnings for a reordered tier'` gave `detection` (modeltiers_test.go:84).

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge on the coordinator's message.
