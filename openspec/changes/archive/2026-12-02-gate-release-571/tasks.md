# Tasks: gate-release-571

## 1. Approval

- [x] 1.1 Owner (or a judge under hold-my-beer) approves the proposal.

## 2. Implementation

- [x] 2.1 Coordinate step 3's gate-file sentence (premise: `.agents/skills/coordinate/SKILL.md:24` ends "Release a PR touching a gate file only when no other approved PR waits, and release no other while it waits for the owner's approval.", while the same paragraph orders "a PR touching a gate file last"; its copy is `internal/bootstrap/templates.go:419`, kept equal by parity). Accept: both copies release the gate-file PR once it is the first approved PR in the order, tell its developer to merge `main`, hand off naming its live head and arm once the approval is posted and its required checks pass, ask the owner only after that handoff, and keep it first until it merges, a PR approved after its release waiting behind it.
- [x] 2.2 Shipped-text literal in `TestInitShipsCoordinatorMergePlan` (`internal/bootstrap/coordinator_test.go:325`); mutation of the template string shown as `detection`; spec delta; `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` output in the handoff.
  Evidence at `277f54f`: `task verify` exit 0; `ateam doctor --check` exit 0; `ateam bench --selftest` exit 0. Mutation (`task mutate:check`, overlay on `internal/bootstrap/templates.go`, `TestInitShipsCoordinatorMergePlan`): dropping `, a PR approved after its release included` → `detection`; dropping `only after that handoff` → `detection`. The spec delta is applied to `openspec/specs/harness/spec.md` at archive (task 3.1).

## 3. Close

- [x] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
