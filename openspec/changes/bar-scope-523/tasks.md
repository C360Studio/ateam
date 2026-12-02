# Tasks: bar-scope-523

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Reviewer contract (premise `.agents/contracts/reviewer.md:9`, `internal/bootstrap/review.go:48`): after the bar, the scope sentence per D1–D3 in both copies. Accept: a bootstrap test asserts the sentence in the generated reviewer contract; `TestCanonicalReviewContracts` keeps the repository copy equal.
- [ ] 2.2 Rule rows (premise `AGENTS.md:89`, `.agents/rules-index.md:40`): the reviewer-bar row names the scope and the `predates this change` listing. Accept: `ateam doctor --check` row parity and `AGENTS.md` under 24,000 bytes.
- [ ] 2.3 `task mutate:check` on 2.1 (drop the sentence from the template); `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 Archive this change after the approving review record.
