# Tasks: invariant-siblings-522

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Developer contract (premise `.agents/contracts/developer.md:5`, `internal/bootstrap/review.go:21`): after `REQUEST CHANGES`, the invariant note per D1 in both copies. Accept: a bootstrap test asserts the sentence in the generated developer contract; `TestCanonicalReviewContracts` keeps the repository copy equal.
- [ ] 2.2 Reviewer contract (premise `.agents/contracts/reviewer.md:7,11`, `internal/bootstrap/review.go:46,50`): name the invariant and sibling paths checked and unchecked (D2); later rounds confirm closure on every path the note lists (D3). Accept: the same test asserts both sentences in the generated reviewer contract.
- [ ] 2.3 Rule rows (premise `AGENTS.md` § 3 reviewer row, `.agents/rules-index.md:40`): add both clauses to the reviewer-bar row in both files. Accept: `ateam doctor --check` row-count parity and `AGENTS.md` under 24,000 bytes.
- [ ] 2.4 `task mutate:check` on 2.1 and 2.2 (drop each sentence from the template); `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 Archive this change after the approving review record.
