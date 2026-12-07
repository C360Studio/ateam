# Proposal: verdict-case-677
Approved-by: Coby Leuschke (2026-12-07) sha256:5860e3887c34

## Track

`design`: the change touches `internal/review/`, a gate file (protocol § 2 Clarify trigger). See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Only a capitalised `Verdict:` line is a review verdict** (D1). When a reviewer pastes tool output such as `task mutate:check`'s `verdict: detection` line into a record, the merge check, pickup and review notify stop reading it as a second verdict, so an approving record with tool output passes without fencing it. In exchange, a reviewer who types `verdict: approve` in lower case gets `has no Verdict: line` and must repost with `Verdict: APPROVE`, the form the template already gives. The value after the label stays case-insensitive. The other options keep lowercase labels and ignore only lines whose value is not a verdict, or change nothing in code and tell reviewers to fence tool output.

## Why

#677: on PR #663 the reviewer's record quoted `task mutate:check` output, whose `verdict: detection (...)` line the record parser counted as a second verdict, so the refreshed `Merge check` failed until the output was fenced. Any tool that prints a lowercase `verdict:` label sets the same trap.

## What Changes

1. `internal/review/gate.go`: `recordVerdicts` and `gateFailedRecord` match the `Verdict:` label case-sensitively, through one shared helper.
2. `internal/review/gate_test.go`: the lowercase-approval case now expects `has no Verdict: line`; new cases: an approval beside unfenced `verdict: detection` output passes, and a later comment naming the reviewer with only a lowercase `verdict:` line is not read as a failed record.
3. `.agents/contracts/reviewer.md` and its template `internal/bootstrap/review.go`: one clause saying the label is case-sensitive.
4. The `harness` Requirement *Merge check requires an approving review verdict* gains that rule and a scenario.

## Scope & Non-Goals

- **In-bounds:** the files above and this change's spec delta.
- **Non-goals:** `ateam mutate`'s output text (other tools print the same label); the value's case; fences and `>` quotation rules; REVIEW-002 file records (`aiprecord.go`).

## Definition of Done

- The new test cases fail against today's code and pass after (`task mutate:check`, `detection`).
- `task verify` and `ateam doctor --check` green; `Gate files` approved by the owner last; change archived per the Close rule.
