# Proposal: approval-digest-specs-602
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:e4c816460e9d

## Track

`design`: it adds a spec Requirement to `harness`, and changes what the shipped `spec-check`, `spec-queue`, `ateam/proposal` status and board approval accept in adopting repositories.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Your approval also covers the change's spec wording** (recommended). Editing a requirement or scenario in the change's own spec files after you approved now marks the approval stale, as editing the proposal or design already does. A change with no spec files keeps the digest it has today.
- **D2. The task list stays outside your approval** (recommended). Ticking tasks, adding review-round tasks and removing the approval hold keep editing it after you approve, so covering it would stale every approval at the first tick.
- **D3. Approving from the board keeps working for changes with spec files** (recommended). The board reads the spec files at the branch head along with the proposal and design, and refuses the write if any of them moved. Alternative: the board refuses such changes and you approve them in your editor.
- **D4. Upgrading stales approvals already given on in-flight changes that have spec files** (recommended). You re-approve each at the digest `spec-queue` prints; the release note says so. Accepting the old digest as well would leave the gap open on exactly those changes. This change has a spec file itself, so once its digest code lands your approval of it turns stale too, and you approve it once more at the new digest before review.

## Why

#602: on semboids PR #47 a judge rejected a change over a contradictory scenario in its spec delta, the developer fixed only the delta, `spec-queue` printed the same digest, and a second judge approved at it. The digest (#272) covers `proposal.md` and `design.md` only, so spec deltas, which carry the normative scenarios tests and reviewers check against, can change after approval unnoticed.

## What Changes

1. The approval digest appends each `specs/<capability>/spec.md` under the change directory, in path order, when any exist (`internal/state/approval.go`).
2. Every caller passes them: the local queue and `spec-check`, the stale-file report, the `ateam/proposal` commit status, and the board's approve endpoint (which lists the change's `specs/` directory through the forge).
3. Spec delta: one ADDED Requirement in `harness`. Protocol, `AGENTS.md` rule row, bootstrap protocol copy, `docs/adoption.md` and `docs/daily-use.md` say the digest covers the spec deltas.

## Scope & Non-Goals

- **In-bounds:** `internal/state` (approval, openspec scan, commit status, forge files), `internal/web/server.go`, their tests, the documents above.
- **Non-goals:** `tasks.md` (D2); #623 (a digest with no name); #608 behaviour; files under `specs/` other than `<capability>/spec.md`. No gate file is touched.

## Definition of Done

- Editing, adding or deleting a change's `specs/*/spec.md` after approval fails `spec-check` naming that file; a change without spec deltas keeps its digest (literal digest test); ticking tasks and archiving leave the digest unchanged; the board refuses a spec delta that moved; mutation checks show `detection`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
