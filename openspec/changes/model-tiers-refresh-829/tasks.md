# Tasks: model-tiers-refresh-829

## 1. Approval

- [ ] 1.1 Owner approves proposal.md and design.md.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Apply the tier entries to `.agents/review-policy.json` (gate file) and `internal/bootstrap/reference-tiers.json`, and `ultra` to the policy's codex `high` band (premise: `.agents/review-policy.json:4-6,10`, `internal/bootstrap/reference-tiers.json:5,16,20,28,31`). Check: `TestReferenceTiersMatchPolicy` and `TestCommittedPolicyTiers` pass.
- [ ] 2.2 Update the pinned lists, and add ranking pairs for each new entry, `ultra` ranking and the offered effort, in `internal/review/` (gate path) tests (premise: `internal/review/compare_test.go:16-22,59,144,159,160`, `internal/review/launch_test.go:53,57`, `internal/review/alias_test.go:34-37`). Check: `go test ./internal/review ./internal/bootstrap` passes; a policy with `ultra` first in the band, and one with an entry in the wrong tier, are each detected.
- [ ] 2.3 Amend ADR 0002: Status, effort parameters, tier and band tables, JSON sketch, loose-text example (premise: `docs/adr/0002-model-tiers-and-effort-bands.md:3,23-24,36-38,46,58-60,64,86`).

## 3. Close

- [ ] 3.1 `task verify`, `ateam doctor --check`; archive this change.
