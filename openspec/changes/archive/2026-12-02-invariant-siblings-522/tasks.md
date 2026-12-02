# Tasks: invariant-siblings-522

## 1. Approval

- [x] 1.1 Owner approves the proposal and design. Judged by codex (gpt-6-astra, high) at sha256:a02178155474 under hold_my_beer (PR #576 comment 2026-12-02T20:42:20Z): D1-D3 A, D4 A.

## 2. Implementation

- [x] 2.1 Developer contract (premise `.agents/contracts/developer.md:5`, `internal/bootstrap/review.go:21`): after `REQUEST CHANGES`, the invariant note per D1 in both copies. Accept: a bootstrap test asserts the sentence in the generated developer contract; `TestCanonicalReviewContracts` keeps the repository copy equal.
- [x] 2.2 Reviewer contract (premise `.agents/contracts/reviewer.md:7,11`, `internal/bootstrap/review.go:46,50`): name the invariant and sibling paths checked and unchecked (D2); later rounds confirm closure on every path the note lists (D3). Accept: the same test asserts both sentences in the generated reviewer contract.
- [x] 2.3 Rule rows (premise `AGENTS.md` § 3 reviewer row, `.agents/rules-index.md:40`): add both clauses to the reviewer-bar row in both files. Accept: `ateam doctor --check` row-count parity and `AGENTS.md` under 24,000 bytes.
- [x] 2.4 `task mutate:check` on 2.1 and 2.2 (drop each sentence from the template); `task verify`, `ateam doctor --check`, `ateam bench --selftest`.
- [x] 2.5 Fold with #538 D2 after merging `main` at 8be8d44 (premise: #538 `design.md` D2, `.agents/contracts/reviewer.md:11`): the 2.2 class sentence and #538's whole-family sentence become one sentence naming paths or cases, the invariant, and the sibling paths checked and unchecked; the rule row merges #523's and #538's clauses with this change's. Accept: `TestGeneratedContractsCarryInvariantScope` and `TestInitReviewerContractPonytailFindings` both pass; `task mutate:check` detects removing the folded clause.

## 3. Close

- [x] 3.1 Archive this change after the approving review record.
