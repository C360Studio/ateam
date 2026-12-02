# Proposal: bar-scope-523
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:9458f576de15

## Track

`quick`: it modifies one existing `model-review` Requirement and adds none, adds no exported surface (the reviewer contract `ateam init` ships already exists; one sentence changes), and touches no boot path, durability/ack behavior or gate file (`internal/bootstrap/review.go` is not under `internal/review/`).

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Two clauses of the blocking bar are scoped to the change.** "Silent data or identifier corruption reachable from a supported input" and "a breach of a never-cut rule" block only when the diff (a) introduces the defect, (b) makes it worse or harder to detect, such as removing the error signal that exposed it, or (c) leaves it inside a boundary the pull request's title, issue or spec delta claims to enforce. A defect already on the base that meets none of the three no longer blocks a pull request that merely passes near it.
- **D2. A blocking finding under those two clauses names which of (a), (b) or (c) it meets** in the review record, so an under-called "worsened" is visible to the owner and the judge. No tool parses it.
- **D3. A defect that meets none goes under `Non-blocking:`** marked `predates this change`, with the base commit and the path that reaches it there. The existing rule that the author files every non-blocking finding as an issue before merge keeps it from being lost.
- **D4. Nothing else in the bar changes.** Regressions, spec or contract violations, missing verification, the caught-by-an-existing-check credit and the round rules stay as they are (issue § Not asked).

## Why

On semsource#488 (2026-11-30) a cancellation fix grew to +1,284 lines over three `REQUEST CHANGES` rounds. Round 2 blocked on an interrupted watch batch that loses objects, which the reviewer itself wrote "predates the revision": a real base bug, fixed in a pull request whose title and issue did not cover it. Round 1's finding, where the diff removed the error signal, would still block under D1 (b).

## What Changes

1. Reviewer contract (repository copy and `ateam init` template in `internal/bootstrap/review.go`): one sentence after the bar.
2. `AGENTS.md` and `.agents/rules-index.md`: the reviewer-bar row names the scope.
3. `model-review` *Review blocking bar and round scope* modified, with a scenario for a predating defect.

## Scope & Non-Goals

- **In-bounds:** `.agents/contracts/reviewer.md`, `internal/bootstrap/review.go`, a bootstrap test, `AGENTS.md`, `.agents/rules-index.md`, the spec delta.
- **Non-goals:** the regression, spec-violation and missing-verification clauses; a machine-readable condition field or any `merge:check` change (gate files); the `review-pr` skill, which defers the bar to the contract; #522's invariant note (PR #576 edits the same contract paragraph's neighbours and the same rule row, so whichever lands second merges `main` and reconciles the row).

## Definition of Done

- A bootstrap test asserts the scope sentence in the reviewer contract `ateam init` writes; `TestCanonicalReviewContracts` keeps the repository copy equal; `task mutate:check` detects dropping the sentence from the template.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived after the approving record.
