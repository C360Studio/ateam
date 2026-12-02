# Tasks: gate-release-571

## 1. Approval

- [ ] 1.1 Owner (or a judge under hold-my-beer) approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Coordinate step 3's gate-file sentence (premise: `.agents/skills/coordinate/SKILL.md:24` ends "Release a PR touching a gate file only when no other approved PR waits, and release no other while it waits for the owner's approval.", while the same paragraph orders "a PR touching a gate file last"; its copy is `internal/bootstrap/templates.go:419`, kept equal by parity). Accept: both copies release the gate-file PR once it is the first approved PR in the order, tell its developer to merge `main`, hand off naming its live head and arm once the approval is posted and its required checks pass, ask the owner only after that handoff, and keep it first until it merges, a PR approved after its release waiting behind it.
- [ ] 2.2 Shipped-text literal in `TestInitShipsCoordinatorMergePlan` (`internal/bootstrap/coordinator_test.go:325`); mutation of the template string shown as `detection`; spec delta; `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` output in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
