# Tasks: mutate-reach-475

## 1. Approval

- [x] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 `diffChangedLines` keeps the per-position comparison when the two files have equal line counts; when the counts differ it marks only the original lines between the common leading and trailing lines, or, for a pure insertion, the original line just below the insertion point (the last line when appended) (premise: `internal/mutate/mutate.go:473-498` compares by index for every input). Accept: a literal table test (replace one line → that line; two separated in-place edits at lines 3 and 9 → exactly {3, 9}; insert at start, middle and end → the line below, or the last line; delete one line → that line; insert inside a run of identical lines → the line just below the run, since the common prefix takes the whole run; a two-line deletion → those two lines) passes, and mutants restoring the positional comparison for unequal lengths, and applying the trim to equal lengths, each show `detection`.
- [x] 2.2 `TestRunOutcomes` gains two cases, each expecting `invalid`: a target file with an unreached function above a reached one and a mutant inserting a line into the unreached function; and a target file with unreached functions on either side of the only reached one and a mutant editing one line in each unreached function in place. Accept: the first fails against today's `diffChangedLines` and the second against a trim applied to equal lengths (mutation checks `detection`).
- [x] 2.3 Spec delta applied; `task verify` and `ateam doctor --check` green; evidence recorded here. Generated checks: not used; the literal table covers each branch and boundary of the one function (equal counts with one and two separated edits; unequal counts with insertion at the first line, the middle, after the last line with and without a trailing newline, one- and two-line deletion, a replace plus an insert, and the ambiguous identical-run insertion), and it has no input grammar, size limit or order-dependent history; the end-to-end cases tie the marked set to `checkReach`'s verdict. Gate files: this change will touch none (`internal/mutate/` and `openspec/` only).
  - Evidence: `TestDiffChangedLines` (literal table) and `TestRunReachUsesChangedLines` (end-to-end: insertion above a reached function → `invalid`; in-place edits on either side of it → `invalid`; a wrong change in the reached function → `survivor`, proving reach is reported) in `internal/mutate`. `task mutate:check`, each `detection`: today's positional comparison (`git show 59afa83` version) against both tests (`insert in the middle: changed lines = map[4..10]`; `insert into the unreached function above: got … verdict=survivor`); the trim applied to equal counts against both tests (`two separated in-place edits: changed lines = map[3..9]`; `in-place edits on either side …: got … verdict=survivor`); a pure insertion marking the line above (`insert in the middle: changed lines = map[3:true]`).
  - Evidence at `db7f4c0`: `task verify` exit 0 (clean tree; `internal/mutate` ok under `-race`), `ateam doctor --check` exit 0. The spec delta lands in `openspec/specs/harness/spec.md` at archive.

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
