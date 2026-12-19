# Tasks: agy-disabled-bucket-804

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md`. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Parse a disabled bucket (premise `internal/usage/antigravity.go:76-88` requires `remaining_fraction` and `reset_time` on every bucket; `internal/usage/usage.go:22-29` `Window` has no disabled field). Rule (judge ruling, PR #809 comment 7869817698): apply the existing bucket checks, allowing a missing `reset_time` only when `disabled` is true; require `remaining_fraction` in 0–1 and validate any supplied `reset_time` as before; on success emit only the group, window and `disabled` true for each disabled bucket; process other buckets as before, Unix epoch omission included; any other parse failure yields `unknown` with its reason. Accept: a test on recorded agy 1.6.1 output, with expected values copied by hand, gets four windows, the last disabled with no figure and no reset time; `TestParseAntigravityRejectsMalformed` still rejects every case, plus two regression cases on a disabled bucket (`remaining_fraction` 1.2 with no `reset_time`; a malformed supplied `reset_time`), `disabled: false` with no `reset_time`, and a non-boolean `disabled`; a disabled bucket with a valid `reset_time` is accepted and its window has no reset time; mutants dropping the disabled handling, keeping its figure, and skipping a disabled bucket's fraction or reset check are `detection`.
- [ ] 2.2 `task verify` and `ateam doctor --check` green; evidence and the generated-checks decision recorded here.

## 3. Close

- [ ] 3.1 After the approving review record, archive this change in a document-only commit.
