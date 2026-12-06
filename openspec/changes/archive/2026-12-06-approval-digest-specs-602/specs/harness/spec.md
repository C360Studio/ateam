## ADDED Requirements

### Requirement: Approval digest covers the change's spec deltas

The approval digest SHALL cover each `specs/<capability>/spec.md` under the change directory, in path order, after `proposal.md` and `design.md`, and SHALL equal the two-file digest when the change has none. `spec-check`, `spec-queue`, the `ateam/proposal` status and the board approve endpoint SHALL use it. `tasks.md` SHALL stay outside it, because the approving edit, task ticks and review rounds edit it after approval.

#### Scenario: Spec delta edited after approval

- **WHEN** an in-flight change's `specs/<capability>/spec.md` is edited, added or deleted after `Approved-by:` was filled with the digest
- **THEN** `ateam state spec-check` exits 1 naming that file and the current digest, and `ateam state spec-queue` labels the change `stale approval`

#### Scenario: Change without spec deltas

- **WHEN** a change has no `specs/` directory
- **THEN** its digest is the same as before this Requirement

#### Scenario: Lifecycle edits after approval

- **WHEN** after approval the hold is removed, tasks are ticked or appended in `tasks.md`, or the change is moved to `openspec/changes/archive/`
- **THEN** the digest is unchanged

#### Scenario: Board approval with a spec delta

- **WHEN** the owner approves from the board a change with spec deltas and one of them differs at the branch head from what the board showed, or moves before the write
- **THEN** the endpoint returns 409 and writes nothing
