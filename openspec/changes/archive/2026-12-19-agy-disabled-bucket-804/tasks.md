# Tasks: agy-disabled-bucket-804

## 1. Approval

- [x] 1.1 Owner approves `proposal.md`. Done: judge codex (gpt-6.3-astra, medium) Yes at sha256:c34f5ca17f53 under hold-my-beer (PR #809 comment 7870049933), committed in d412915.

## 2. Implementation

- [x] 2.1 Parse a disabled bucket (premise `internal/usage/antigravity.go:76-88` requires `remaining_fraction` and `reset_time` on every bucket; `internal/usage/usage.go:22-29` `Window` has no disabled field). Rule (judge ruling, PR #809 comment 7869817698): apply the existing bucket checks, allowing a missing `reset_time` only when `disabled` is true; require `remaining_fraction` in 0–1 and validate any supplied `reset_time` as before; on success emit only the group, window and `disabled` true for each disabled bucket; process other buckets as before, Unix epoch omission included; any other parse failure yields `unknown` with its reason. Accept: a test on recorded agy 1.6.1 output, with expected values copied by hand, gets four windows, the last disabled with no figure and no reset time; `TestParseAntigravityRejectsMalformed` still rejects every case, plus two regression cases on a disabled bucket (`remaining_fraction` 1.2 with no `reset_time`; a malformed supplied `reset_time`), `disabled: false` with no `reset_time`, and a non-boolean `disabled`; a disabled bucket with a valid `reset_time` is accepted and its window has no reset time; mutants dropping the disabled handling, keeping its figure, and skipping a disabled bucket's fraction or reset check are `detection`.
  Mutation (`ateam mutate`, overlay; claude, opus, medium), all `detection`: in `TestParseAntigravityDisabledBucket`, `reset_time` required again, the figure kept, the reset time kept, the window not marked disabled; in `TestParseAntigravityRejectsMalformed`, a disabled bucket's fraction check skipped, its reset check skipped, a missing `reset_time` allowed on every bucket; in `TestReadAntigravityRunsAgy`, `reset_time` required again.
  Generated checks: not used. Three inputs interact (disabled, fraction, reset time) with no stated law or history; the tables name disabled with a missing, valid, malformed and unencodable reset, with a fraction in range, above 1 and missing, and an active bucket with a missing reset.
- [x] 2.2 `task verify` and `ateam doctor --check` green; evidence and the generated-checks decision recorded here.
  Evidence at 5ad0890 (claude, opus, medium): `task verify` exit 0 through the clean-tree check; `go run ./cmd/ateam doctor --check` exit 0, no violations (warnings only). The generated-checks decision is under 2.1.

## 3. Review round 1 (comment 7870240510, REQUEST CHANGES)

- [x] 3.1 Refuse an explicit null in the two optional bucket fields (premise: `*string` and `bool` in `internal/usage/antigravity.go` decoded a supplied null `reset_time` or `disabled` as an omitted key). Accept: both cases the reviewer gave are rejected by `TestParseAntigravityRejectsMalformed` and read `unknown` with the field named and no window in `TestReadAntigravityRunsAgy`; the string-flag case carries a valid reset.
  Done: both fields stay raw and `decodeSupplied` refuses null. Also covered: a null reset on an active bucket, a numeric reset, and a null fraction or window on a disabled bucket. Mutants (`ateam mutate`, overlay), all `detection`: null `disabled` and null `reset_time` each read as omitted, in both tests; a wrong-typed `disabled` ignored; and the eight of 2.1 again on the changed code.

## 4. Review round 2 (comment 7870386458, REQUEST CHANGES)

- [x] 4.1 Check every occurrence of `reset_time` and `disabled` (premise: round 1's raw fields were checked after decoding, so a repeated or case-variant key replaced a malformed value unseen). Accept: every malformed form of the two fields, alone or overwritten, is rejected wherever the base rejects it, except a missing `reset_time` on a bucket with `disabled` true; a host case reads `unknown` with no window.
  Done: `optional[T]` refuses a null, a wrong type and a second occurrence as each is decoded, which replaces `decodeSupplied`. Found while comparing with the base: a repeated `buckets`, `groups`, `data` or `command` key decodes over earlier elements, so a stale `disabled` excused a missing reset on another bucket; `agyBucket` now decodes into a fresh value. Stricter than the base: two valid values for one of these fields are refused, and buckets are no longer merged across a repeated container key.
  Tests: `TestParseAntigravityOptionalFieldForms` enumerates every pair of forms of the two fields, single and repeated in both letter cases, against the spec's rule; `TestParseAntigravityRepeatedContainersKeepBucketsApart`; a host case in `TestReadAntigravityRunsAgy`.
  Generated check (replaces the decision under 2.1), run once as an overlay and not kept, since it needs a copy of the base parser: 600000 random documents, seed 804, repeated and case-variant keys at every level, against the parser at ceafac5. Rule: what the new parser accepts, the base accepts once each bucket with `disabled` true and no reset is given a valid one, with equal active windows. Result: 3413 accepted, 1974 disabled windows, 362 accepted with a repeated container, no violation; the round-1 code fails it.
  Mutants (`ateam mutate`, overlay), all `detection`: repeats allowed, null allowed, type error ignored, bucket decoded over the earlier one, and the eight of 2.1 on the changed code.

## 5. Close

- [x] 5.1 After the approving review record, archive this change in a document-only commit. Done: round-3 `Verdict: APPROVE` at af1059c (comment 7870535298).
