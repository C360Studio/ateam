# Tasks: model-tiers-refresh-797

## 1. Approval

- [x] 1.1 Owner approved proposal.md and design.md at sha256:e3b53fd743e3 on 2026-12-12 ("Approve #797 at sha256:e3b53fd743e3 as recommended", passed on unchanged by the coordinator); D1, D2 and D3 take the recommended options.

## 2. Implementation

- [x] 2.1 Add `codex:gpt-6.3-astra` and `claude:claude-fable-5-2` to `frontier`, `codex:gpt-6.2-sol` to `workhorse` and `claude:claude-haiku-5-5` to `light`, each before its older family member, plus any D2/D3 ruling (premise: `.agents/review-policy.json:4-6`, `internal/bootstrap/reference-tiers.json:7,8,15,22`). Check: `ateam review compare` passes each new entry as reviewer against an implementer of its tier; `ateam review request --dry-run` lists each ahead of its older member.
  Evidence: `review compare` and `review request` rule by `origin/main`'s policy, so on the branch they still see the old tiers. Run against the branch policy in a scratch repository (`compare: policy: working tree`), compare exits 0 for claude:opus:high <- codex:gpt-6.3-astra:high, codex:gpt-6.3-astra:high <- claude:claude-fable-5-2:high, claude:sonnet:medium <- codex:gpt-6.2-sol:medium and codex:gpt-6-luna:high <- claude:claude-haiku-5-5:high, and exits 1 for claude:opus:low <- codex:gpt-6.2-sol:high (workhorse, weaker). The offer order is covered by `TestEligibleReviewers`; `review request --dry-run 798` still lists gpt-6.2-astra first until merge.
- [x] 2.2 Update the ADR table copy and pinned orders (premise: `internal/review/compare_test.go:16-18,59`, `internal/review/launch_test.go:49-57`). Check: `go test ./internal/review ./internal/bootstrap` passes; a mutant policy omitting one new entry is detected by `TestCommittedPolicyTiers`.
  Evidence (cp + SHA-256, restored and matched): dropping `codex:gpt-6.2-sol` from the policy fails `TestCommittedPolicyTiers` (`committed model_tiers`): detection. Moving `claude:claude-haiku-5-5` to `workhorse` in both the policy and `adrPolicy()` fails its new alias-pair check (`light tier, weaker than implementer claude (claude-haiku-5-5, high) at workhorse tier`): detection.
- [x] 2.3 Amend ADR 0002 Status, § 1 table and JSON sketch (premise: `docs/adr/0002-model-tiers-and-effort-bands.md:3,36-38,58-60`).

## 3. Close

- [ ] 3.1 `task verify`, `ateam doctor --check`; archive this change.
