# Tasks: mutate-reach-475

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 `diffChangedLines` keeps the per-position comparison when the two files have equal line counts; when the counts differ it marks only the original lines between the common leading and trailing lines, or, for a pure insertion, the original line just below the insertion point (the last line when appended) (premise: `internal/mutate/mutate.go:473-498` compares by index for every input). Accept: a literal table test (replace one line → that line; two separated in-place edits at lines 3 and 9 → exactly {3, 9}; insert at start, middle and end → the line below, or the last line; delete one line → that line; insert inside a run of identical lines → one line in that run; a two-line deletion → those two lines) passes, and mutants restoring the positional comparison for unequal lengths, and applying the trim to equal lengths, each show `detection`.
- [ ] 2.2 `TestRunOutcomes` gains two cases, each expecting `invalid`: a target file with an unreached function above a reached one and a mutant inserting a line into the unreached function; and a target file with unreached functions on either side of the only reached one and a mutant editing one line in each unreached function in place. Accept: the first fails against today's `diffChangedLines` and the second against a trim applied to equal lengths (mutation checks `detection`).
- [ ] 2.3 Spec delta applied; `task verify` and `ateam doctor --check` green; evidence recorded here. Generated checks: decided at implementation, recorded here with the reason (candidate law: for an orig and a mutant equal outside one contiguous hunk, the marked set lies inside that hunk's original range or is its insertion neighbour). Gate files: this change will touch none (`internal/mutate/` and `openspec/` only).

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
