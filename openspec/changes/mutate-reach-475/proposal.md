# Proposal: mutate-reach-475
Approved-by:

## Track

`quick`: it adds one scenario to the existing `harness` Requirement *Non-destructive Go -overlay mutation checks and PBT discipline*, touches one capability and one package (`internal/mutate`), adds no exported surface (no command, flag, file or setting), and touches no boot path, durability or ack behaviour, gate file or `design_paths` glob (the policy declares none).

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. A mutant that adds or removes lines is judged only on the lines it actually changed** (recommended). Today, when a mutant adds or removes a line, every line below it counts as changed, so a test that never runs the changed code but runs anything further down the file is reported as a `survivor` ("reached the wrong change") instead of `invalid`. After the fix that mutant is `invalid`, as it already is when the mutant only edits a line in place. The check compares the two files from the top and from the bottom and counts as changed only what lies between the matching parts. The other option is a full line-by-line diff that also separates two distant edits in one mutant: more code for a case the checks here rarely use (one wrong change per mutant).
- **D2. A mutant that only inserts lines counts as reaching the original line just below the insertion** (recommended), or the last line when it appends at the end. The inserted text has no line in the unchanged file whose coverage the check reads, so one neighbour must stand in for it; the line below is inside the same block in the usual case of a statement added to a function or branch body. The other option counts both neighbours, which reports `survivor` for a line added as the first statement of a branch the test never enters, since the branch's opening line runs.

## Why

#475, from the whole-repository review at `review/whole/2026-11-28-7629666` (reproduced at `59afa83`): `diffChangedLines` (`internal/mutate/mutate.go:473-498`) compares the files line by line by position, so adding `x++` to an unreached function above a reached one marks lines 4 to 10 changed and `checkReach` reports reach. It never produces a false `detection`; it turns `invalid` into `survivor`.

## What Changes

1. `diffChangedLines`: skip the common leading and trailing lines and mark only the original lines between them, or the line below the insertion point when nothing in the original lies between them.
2. Tests: a literal table for the changed-line set (replace, insert at start, middle and end, delete, an edit inside repeated lines), and an end-to-end `ateam mutate` case that inserts a line into an unreached function above a reached one and expects `invalid`.

## Scope & Non-Goals

- **In-bounds:** `internal/mutate/mutate.go`'s `diffChangedLines`, `internal/mutate/mutate_test.go`, this change's spec delta.
- **Non-goals:** a general diff algorithm (D1's other option); column-level reach (coverage blocks still match by line, as today); the other mutate outcomes.

## Definition of Done

- The new tests shown able to fail by `task mutate:check` (`detection`) against today's positional comparison.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
