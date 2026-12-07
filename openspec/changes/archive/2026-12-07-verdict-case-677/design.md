# Design: verdict-case-677

Drafted in the developer run: claude, opus (`claude-opus-5-5`), medium effort.

## Context

- `internal/review/gate.go:1228` `recordVerdicts` keeps every line outside fences and `>` quotes whose trimmed text starts with `Verdict:` under `strings.EqualFold` (`:1232`), so `verdict:` counts.
- `internal/review/gate.go:1261` `gateFailedRecord` uses the same case-insensitive test to decide a later comment "tries" to be a record.
- `internal/review/gate.go:1213` `gateVerdict` fails a record with more than one such line (`has %d Verdict: lines`).
- `internal/review/recordcomment.go:53` `ParseRecordComment` takes its `Verdict` from `recordVerdicts`; pickup, `ateam review notify` (`internal/state/commitstatus.go:181`) and `ateam review request` (`cmd/ateam/reviewlaunch.go:334`) read that field, so one helper covers every reader.
- `internal/mutate/mutate.go:519` prints `verdict: %s (%s)`; PR #663's comments carry `  verdict: detection (...)` unfenced beside `Verdict: APPROVE`.
- `internal/review/gate_test.go:922` case `approval in lower case with spaces` asserts `  verdict:   approve  ` passes; added in 36594e2 (#201, #211) with no issue text requiring lowercase.
- `.agents/contracts/reviewer.md:21` and `internal/bootstrap/review.go:20` tell reviewers to write `Verdict: APPROVE`; the template at `:25` prints `Verdict: APPROVE | REQUEST CHANGES`.

## Goals / Non-Goals

- Goals: tool output with a lowercase `verdict:` label never counts as a record's verdict, on every reader.
- Non-goals: other tools' output formats; the value's case; fence and quote rules.

## Decisions

**D1. What counts as a verdict line (recommended: a).**
(a) The label must be exactly `Verdict:`; the value stays case-insensitive. Cost: one helper, two call sites, one flipped test case, one contract clause. Blast radius: a lowercase `verdict: approve` record fails closed with `has no Verdict: line`; the reviewer reposts. Forecloses lowercase labels.
(b) Keep the label case-insensitive and count only lines whose value is `APPROVE` or `REQUEST CHANGES`. Cost: similar. Blast radius: `Verdict: APPROVE` beside `Verdict: LGTM` would newly pass (today it fails as two lines), and a lone `Verdict: LGTM` reports `has no Verdict: line` instead of naming the value. Weakens the gate.
(c) Code unchanged; the reviewer contract says to fence tool output. Cost: one sentence. Leaves the trap for every reviewer who misses the sentence.
Adopter seam: reviewers writing the template's `Verdict:` see no change; one writing lowercase gets a named failure and reposts. Doing nothing keeps failing records that quote mutation output.

## Preserved behaviour

Fence and `>` handling; one-verdict rule; value matching; every message text.

## Risks / Trade-offs

- An open PR whose only record says lowercase `verdict: approve` would fail its next `Merge check` run. On 2026-12-07 no open PR (#683 to #693) had a comment line starting `verdict: approve` or `verdict: request` in lower case; the failure names the fix.

## Migration Plan

None.

## Open Questions

None needing an owner ruling beyond D1's recommended option.
