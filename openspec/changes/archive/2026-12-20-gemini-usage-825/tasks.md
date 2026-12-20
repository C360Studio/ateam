# Tasks: gemini-usage-825

Gate files this change will edit: none on the list in `scripts/gate-files.sh`.

## 1. Approval

- [x] 1.1 Owner approves `proposal.md`. Done: cglusky, 2026-12-20, at sha256:9dc33e49795d, passed on by the coordinator.

## 2. Implementation

- [x] 2.1 Once PR #817 (#807) has merged and the coordinator has messaged, merge `main` and compare both MODIFIED Requirements with it. Accept: each differs from `main`'s text only by this change's edits; any other difference is rebuilt and, since the digest covers the deltas, goes back for approval.
  Done at `main` 71ec990: both Requirements there equal the text the deltas were built on, so the digest stands.
- [x] 2.2 `internal/usage/antigravity.go`: read only the group named exactly `Gemini Models`, decoding no other group's buckets; no such group is an error naming it; a bucket with no `reset_time` gives a window with no `resets_at` (premise: lines 88-142 validate every group and refuse a missing `reset_time` unless `disabled`). The null, repeated-key, fraction and malformed-time checks stay for Gemini buckets. Delete what this leaves without a purpose, and correct the comments on `agyBucket` and `parseAntigravity`, which say only a disabled bucket may lack `reset_time`. Accept: a test on the real output of #825, expected values copied by hand, gets exactly the two Gemini windows; a Gemini bucket with no `reset_time` keeps its figure; malformed buckets in another group change nothing; every other case of `TestParseAntigravityRejectsMalformed` is still refused on a Gemini bucket; a disabled Gemini bucket has no figure.
  Done: groups and buckets stay raw until the Gemini group is found, so `agyBucket.UnmarshalJSON` is gone: a repeated container key now replaces the earlier value. Recording: `testdata/agy-usage-no-reset.json` holds the groups quoted in #825. `TestParseAntigravityOptionalFieldForms` accepts a missing `reset_time` for each form of `disabled`.
- [x] 2.3 Mutation checks, each `detection`: the other group kept, `reset_time` required again, a missing Gemini group read as `ok`, the disabled figure kept.
  Done (`ateam mutate`, overlay; claude, opus, medium), all `detection`: the other group kept, and `main`'s parser, in `TestParseAntigravityRecordedOutput`; `reset_time` required again and the disabled figure kept in `TestParseAntigravityGeminiBuckets`; no Gemini window read as `ok` and a fraction above 1 allowed in `TestParseAntigravityRejectsMalformed`; the epoch shown in `TestParseAntigravityOptionalFieldForms`. `reset_time` required again is a `survivor` in `TestParseAntigravityRecordedOutput`, as expected: every recorded Gemini limit has one.
- [x] 2.4 `.agents/skills/coordinate/SKILL.md` step 5 and the literal at `internal/bootstrap/coordinator_test.go:842`: a Gemini run through Antigravity spends every `antigravity` window, and a run on another model through it has no reading and is never held. Accept: `TestInitShipsUsageHold` pins the new sentence and fails on the old skill text.
- [x] 2.5 `docs/daily-use.md:104` says the same, and the `disabled` case in `cmd/ateam/usage_test.go:53` uses a Gemini window. Accept: a search for `Claude and GPT` outside `openspec/changes/` finds only recordings and tests that prove the group is ignored.
- [x] 2.6 `task verify` and `ateam doctor --check` green; evidence and the generated-checks decision recorded here.
  Evidence at 3d08faa (claude, opus, medium): every gate of `task verify` exit 0, run as separate tasks (six in parallel, then `test:unit` with `-race`), and the tree clean after; `ateam doctor --check` exit 0. Live `ateam usage` and `--json` (agy 1.6.1, 2026-12-20) show the two Gemini limits only.
  Generated checks: not used. `TestParseAntigravityOptionalFieldForms` already enumerates every pair of forms of the two optional fields, single and repeated; the group rule adds one name comparison with named cases on each side of it.

## 3. Review round 1 (comment 7890010647, REQUEST CHANGES)

- [x] 3.1 Refuse a group without a nonempty name, and a Gemini group without a bucket, each before any window is taken (premise: the string `Name` kept an earlier value over a later null, and the count over all groups hid a bad group beside a good one). Accept: each case the reviewer gave reads `unknown` through the reader; a named other group with broken buckets still reads `ok`.
  Done in `TestReadAntigravityRunsAgy`. Mutants (`ateam mutate`, overlay), all `detection`: the round-0 parser, an empty name allowed, an unnamed group skipped, the bucket check dropped, and the other group's buckets decoded. Gate evidence is in the pull request description.

## 4. Close

- [x] 4.1 After the approving review record, archive this change in a document-only commit. Done: round-2 `Verdict: APPROVE` at ff04c97 (comment 7890146430).
