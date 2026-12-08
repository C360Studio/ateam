# Tasks: outside-design-read-639

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1: `roundsStop` adds one stderr line offering an outside design read by an architect run (premise: `cmd/ateam/reviewlaunch.go:406`, which offers only the continue line at `:412`). Accept: the third-rejection test at `cmd/ateam/reviewlaunch_test.go:933` asserts the line; a mutant dropping it gives `detection` under `task mutate:check`.
- [ ] 2.2 D1, D4: coordinator contract and skill list the outside read as the first of three options in the owner message at the third rejection; on the owner's or judge's pick the coordinator starts an architect run (premises: `.agents/contracts/coordinator.md:7`, `:9`; `.agents/skills/coordinate/SKILL.md:22`, `:34`). Accept: `internal/bootstrap/coordinator_test.go:155-158` pins updated and passing.
- [ ] 2.3 D1: judge contract may rule "outside design read" instead of a continue line (premise: `.agents/contracts/judge.md:13`). Accept: `coordinator_test.go:156` pin passes.
- [ ] 2.4 D2, D3: architect contract gains the round-limit read: inputs (review records, design, base), the three questions answered in `design.md`, model choice (premise: `.agents/contracts/architect.md:3`, which works only on a change Clarify put on `design`). Accept: `ateam doctor --check` green.
- [ ] 2.5 Docs: `docs/daily-use.md:85`, `docs/model-review.md:160-167`, `docs/adr/0003-roles-and-routes.md:31` one clause each. Accept: `task verify`.
- [ ] 2.6 Spec delta applied; `task verify` and `ateam doctor --check` green; evidence recorded here. Generated checks: not needed (one fixed line of text, no input grammar).

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/model-review/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
