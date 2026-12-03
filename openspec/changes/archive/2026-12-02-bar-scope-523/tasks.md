# Tasks: bar-scope-523

## 1. Approval

- [x] 1.1 Owner approves the proposal. Judged by codex (gpt-6-astra, high) at `sha256:9458f576de15` under `hold_my_beer` (ruling on PR #578), not owner-approved.

## 2. Implementation

- [x] 2.1 Reviewer contract (premise `.agents/contracts/reviewer.md:9`, `internal/bootstrap/review.go:48`): after the bar, the scope sentence per D1–D3 in both copies. Accept: a bootstrap test asserts the sentence in the generated reviewer contract; `TestCanonicalReviewContracts` keeps the repository copy equal.
- [x] 2.2 Rule rows (premise `AGENTS.md:89`, `.agents/rules-index.md:40`): the reviewer-bar row names the scope and the `predates this change` listing. Accept: `ateam doctor --check` row parity and `AGENTS.md` under 24,000 bytes.
- [x] 2.3 `task mutate:check` on 2.1 (drop the sentence from the template); `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [x] 3.1 Archive this change after the approving review record.
