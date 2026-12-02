# Proposal: clean-merge-554
Approved-by: Coby Leuschke (2026-12-02) sha256:98bce235dcf0

## Track

`design`: it edits a gate file, `internal/review/gate.go`. One capability (`harness`), no new Requirement. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A merge of `main` after an approving review keeps that review when the only pull-request files it touches are documents** (D1). The usual case is a spec file: a merged neighbour edited `openspec/specs/<capability>/spec.md`, and the archive commit then edits the same file. Today that costs a fresh review round with no code changed. After the change, the merge counts like a documents-only commit, which the gate already accepts after a review. A merge that touches a pull-request code file, a reviewer contract or the review-pr skill still needs a new review, as it does today.
- **The informational review-record status and the docs say the same thing** (D1). The local copy of the rule that sets `ateam/review-record` changes with the gate, so the status stays "current at head" in the same case.

## Why

#554: on PR #550 the developer merged `main` (cbdaf62) after the approving record at 90ebfce, then archived its change (3281041). Both commits touch `openspec/specs/harness/spec.md`, so the archive made the merge's file a PR file and `Merge check` failed on a merge with no conflict and no code change. The Close order (archive after the record, merge `main` before arming) makes this happen whenever an earlier PR on the same capability lands in between.

## What Changes

1. `gateCommitAllowed` (`internal/review/gate.go`): a merge of `main` fails only on a shared file that is code.
2. `recordStillCurrent` (`internal/state/commitstatus.go`), its copy for the status: the same.
3. `harness` spec, `docs/adoption.md` and `docs/daily-use.md` say "code files".

## Scope & Non-Goals

- **In-bounds:** the two functions above, their tests (`internal/review/gate_test.go`, `internal/state/commitstatus_test.go`), the spec delta and the two doc lines.
- **Non-goals:** Gitea, where every later commit still needs a new review. Telling a clean merge of a code file that both sides changed from a resolved one (D1 b, c). Changing the Close order. The dormant `ateam review check` binding (`docs/model-review.md:138`).

## Definition of Done

- A gate test reproduces #554 (merge touching `openspec/specs/harness/spec.md`, then a docs-only archive commit touching it) and passes. The existing "merge of main touching a changed file" case still fails, and a new case for a shared `.agents/contracts/` file fails too. `task mutate:check` reports `detection` when the change is reverted in each copy.
- `task verify`, `ateam doctor --check` and `ateam bench --selftest` are green. The owner's `gate-change-approved` is on the final head, and the change is archived per the Close rule.
