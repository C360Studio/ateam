# Tasks: reviewer-ponytail-538

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Reviewer contract (premise `.agents/contracts/reviewer.md:9`, `internal/bootstrap/review.go:48`): after the bar, one paragraph per D1–D3: apply the Ponytail ladder in `AGENTS.md` to findings; a `shortcut:` interim with an open linked issue stops approval only where a supported input does worse than the base, else it is listed as a follow-up on that issue; a finding with a family of cases names the family and the smallest correction closing it in round one. Accept: a bootstrap test asserts the paragraph's literals in the generated reviewer contract; `TestCanonicalReviewContracts` keeps the repository copy equal.
- [ ] 2.2 Rule rows (premise `AGENTS.md:89`, `.agents/rules-index.md:40`): the reviewer-bar row names the interim rule and the first-round family. Accept: `ateam doctor --check` row parity and `AGENTS.md` under 24,000 bytes.
- [ ] 2.3 If #522 (PR #576) has landed, fold its sibling-places sentence and D2 into one sentence naming places or cases (premise: #522 design D2). Accept: one sentence in both copies; `TestCanonicalReviewContracts` green.
- [ ] 2.4 `task mutate:check` on 2.1 (drop the paragraph from the template); `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 Archive this change after the approving review record.
