# Tasks: model-tiers-refresh-829

## 1. Approval

- [x] 1.1 Owner approved proposal.md and design.md at sha256:e3fe67b3e08e on 2026-12-26 ("I approve the #829 proposal at sha256:e3fe67b3e08e", passed on unchanged by the coordinator).

## 2. Implementation

- [x] 2.1 Apply the tier entries to `.agents/review-policy.json` (gate file) and `internal/bootstrap/reference-tiers.json`, and `ultra` to the policy's codex `high` band (premise: `.agents/review-policy.json:4-6,10`, `internal/bootstrap/reference-tiers.json:5,16,20,28,31`). Check: `TestReferenceTiersMatchPolicy` and `TestCommittedPolicyTiers` pass.
- [x] 2.2 Update the pinned lists, and add ranking pairs for each new entry, `ultra` ranking and the offered effort, in `internal/review/` (gate path) tests (premise: `internal/review/compare_test.go:16-22,59,144,159,160`, `internal/review/launch_test.go:53,57`, `internal/review/alias_test.go:34-37`). Check: `go test ./internal/review ./internal/bootstrap` passes; a policy with `ultra` first in the band, and one with an entry in the wrong tier, are each detected.
  Evidence (cp + SHA-256, restored and matched): `ultra` first in the band, Terra in `workhorse` and Helium in `workhorse` (each in both the policy and `adrPolicy()`), and Opus 5.6 or `ultra` missing from the policy alone, each fail the expected assertion: detection. `internal/review/recordcomment_test.go:59` also used Argon through `adrPolicy()` and now uses Neon.
- [x] 2.3 Amend ADR 0002: Status, effort parameters, tier and band tables, JSON sketch, loose-text example (premise: `docs/adr/0002-model-tiers-and-effort-bands.md:3,23-24,36-38,46,58-60,64,86`).

## 3. Close

- [x] 3.1 `task verify`, `ateam doctor --check`; archive this change.
