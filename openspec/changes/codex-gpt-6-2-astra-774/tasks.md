# Tasks: codex-gpt-6-2-astra-774

## 1. Approval

- [ ] 1.1 Owner approves proposal.md and design.md together. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Add `codex:gpt-6.2-astra` before `codex:gpt-6-astra` in `frontier` (premise: `.agents/review-policy.json:4`, `internal/bootstrap/reference-tiers.json:7`). Check: `ateam review compare --implementer claude:opus:high --reviewer codex:gpt-6.2-astra:high` exits 0; `ateam doctor --models` no longer warns on gpt-6.2-astra; `ateam review request --dry-run` lists it before gpt-6-astra.
- [ ] 2.2 Update the ADR table copy (premise: `internal/review/compare_test.go:16`). Check: `go test ./internal/review -run TestCommittedPolicyTiers` and `go test ./internal/bootstrap -run TestReferenceTiersMatchPolicy` pass; a mutant policy that omits the entry detects.
- [ ] 2.3 Amend ADR 0002 Status, § 1 table and JSON (premise: `docs/adr/0002-model-tiers-and-effort-bands.md:3,36,58`).

## 3. Close

- [ ] 3.1 `task verify`, `ateam doctor --check`; archive this change.
