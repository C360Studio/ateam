# Tasks: gemini-usage-825

Gate files this change will edit: none on the list in `scripts/gate-files.sh`.

## 1. Approval

- [x] 1.1 Owner approves `proposal.md`. Done: cglusky, 2026-12-20, at sha256:9dc33e49795d, passed on by the coordinator.

## 2. Implementation

- [ ] 2.1 Once PR #817 (#807) has merged and the coordinator has messaged, merge `main` and compare both MODIFIED Requirements with it. Accept: each differs from `main`'s text only by this change's edits; any other difference is rebuilt and, since the digest covers the deltas, goes back for approval.
- [ ] 2.2 `internal/usage/antigravity.go`: read only the group named exactly `Gemini Models`, decoding no other group's buckets; no such group is an error naming it; a bucket with no `reset_time` gives a window with no `resets_at` (premise: lines 88-142 validate every group and refuse a missing `reset_time` unless `disabled`). The null, repeated-key, fraction and malformed-time checks stay for Gemini buckets. Delete what this leaves without a purpose, and correct the comments on `agyBucket` and `parseAntigravity`, which say only a disabled bucket may lack `reset_time`. Accept: a test on the real output of #825, expected values copied by hand, gets exactly the two Gemini windows; a Gemini bucket with no `reset_time` keeps its figure; malformed buckets in another group change nothing; every other case of `TestParseAntigravityRejectsMalformed` is still refused on a Gemini bucket; a disabled Gemini bucket has no figure.
- [ ] 2.3 Mutation checks, each `detection`: the other group kept, `reset_time` required again, a missing Gemini group read as `ok`, the disabled figure kept.
- [ ] 2.4 `.agents/skills/coordinate/SKILL.md` step 5 and the literal at `internal/bootstrap/coordinator_test.go:842`: a Gemini run through Antigravity spends every `antigravity` window, and a run on another model through it has no reading and is never held. Accept: `TestInitShipsUsageHold` pins the new sentence and fails on the old skill text.
- [ ] 2.5 `docs/daily-use.md:104` says the same, and the `disabled` case in `cmd/ateam/usage_test.go:53` uses a Gemini window. Accept: a search for `Claude and GPT` outside `openspec/changes/` finds only recordings and tests that prove the group is ignored.
- [ ] 2.6 `task verify` and `ateam doctor --check` green; evidence and the generated-checks decision recorded here.

## 3. Close

- [ ] 3.1 After the approving review record, archive this change in a document-only commit.
