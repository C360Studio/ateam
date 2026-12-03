# Proposal: gate-draft-findings-605
Approved-by: Coby Leuschke (2026-12-03) sha256:ed6362a0e824

## Track

`design`: it changes `internal/review/gate.go`, a gate file (protocol § 4 *Gate files*), so the fix also needs the owner's `gate-change-approved` before it can merge. It adds no Requirement and no exported surface.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. The merge check fails on a review finding even when the pull request is a draft** (recommended). Today, when a pull request is turned back into a draft in the half minute between the event and the check reading it, a missing or stale review record passes under the required check's name, and that pass stands after it is marked ready until the rerun reports. After this change the check goes red instead. Drafts are still skipped before the check starts, as now, so a draft you leave alone sees no change; running `task merge:check` by hand on a draft now exits 1 with its findings instead of 0.
- **D2. No new spec Requirement.** The existing merge-gate Requirement already says only non-draft code pull requests are judged by the workflow; the test cites it, and a mutation check proves the test fails if the draft pass returns.

## Why

#605, from the whole-repository review at `review/whole/2026-12-03-17fb68e` (critical class): the workflows skip drafts from the event payload, but the gate reads the live pull request about 35 s later and, finding it a draft, turns every review finding into exit 0. A success then lands on `Merge check` at that head.

## What Changes

1. `internal/review/gate.go`: the review check's draft branch goes; findings always fail.
2. The two tests that assert a draft passes (`internal/review/gate_test.go`, `internal/bootstrap/mergecheck_test.go`) assert exit 1 with the findings on both forges.

## Scope & Non-Goals

- **In-bounds:** `internal/review/gate.go`, `internal/review/gate_test.go`, `internal/bootstrap/mergecheck_test.go`, this change.
- **Non-goals:** the workflows' draft skip and job names (unchanged, both forges); the awaiting probe; passing the event's draft flag to the gate (design D1 option B); #604/#603 (PR #626), which also touch `internal/review/` and merge first.

## Definition of Done

- The gate never exits 0 with review findings; the draft test asserts exit 1 on GitHub and Gitea; `task mutate:check` restoring the draft branch reports `detection`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived after the approving record; owner's gate approval at the live head.
