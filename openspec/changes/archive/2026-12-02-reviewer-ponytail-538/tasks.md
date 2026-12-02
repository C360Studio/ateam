# Tasks: reviewer-ponytail-538

## 1. Approval

- [x] 1.1 Judge approves the proposal and design.

## 2. Implementation

- [x] 2.1 Reviewer contract (premise `.agents/contracts/reviewer.md:9`, `internal/bootstrap/review.go:48`): after the bar, one paragraph per D1–D3: apply the Ponytail ladder in `AGENTS.md` to findings; a `shortcut:` interim with an open linked issue stops approval only where a supported input does worse than the base, else it is listed as a follow-up on that issue; a finding with a family of cases names the family and the smallest correction closing it in round one. Accept: a bootstrap test asserts the paragraph's literals in the generated reviewer contract; `TestCanonicalReviewContracts` keeps the repository copy equal. Evidence: one paragraph after the bar in `.agents/contracts/reviewer.md` and `internal/bootstrap/review.go`; `TestInitReviewerContractPonytailFindings` asserts four literals from the Requirement in the contract `ateam init` writes under the default and `aip` record modes.
- [x] 2.2 Rule rows (premise `AGENTS.md:89`, `.agents/rules-index.md:40`): the reviewer-bar row names the interim rule and the first-round family. Accept: `ateam doctor --check` row parity and `AGENTS.md` under 24,000 bytes. Evidence: both rows gain the Ponytail clause; `ateam doctor --check` passed (`violations: null`), `AGENTS.md` 15,349 bytes. Reconciled after merging `main` at 3f67693 (#523): the clause follows #523's scoped-bar row, 15,581 bytes.
- [~] 2.3 If #522 (PR #576) has landed, fold its sibling-places sentence and D2 into one sentence naming places or cases (premise: #522 design D2). Accept: one sentence in both copies; `TestCanonicalReviewContracts` green. Pending: #522 (PR #576) was OPEN at implementation (2026-12-02); whichever of the two merges second does the fold. At archive (approving record by codex (gpt-6-astra, high), PR #580 comment 7359999696) #576 was still open, so the fold passes to #522's PR when it merges `main`.
- [x] 2.4 `task mutate:check` on 2.1 (drop the paragraph from the template); `task verify`, `ateam doctor --check`, `ateam bench --selftest`. Evidence: `task mutate:check` with the paragraph line dropped from the template: `verdict: detection` (TestInitReviewerContractPonytailFindings failed with `generated reviewer contract lacks`, after-run passed).

## 3. Close

- [x] 3.1 Archive this change after the approving review record.
