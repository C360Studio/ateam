## MODIFIED Requirements

### Requirement: Non-destructive Go -overlay mutation checks and PBT discipline

`ateam mutate` (`task mutate:check`) SHALL execute baseline, mutant (`go test -overlay`), after-run, and coverage-reach checks without modifying any file in the repository tree, classifying outcomes strictly as `detection` (exit 0), `survivor` (exit 1), `invalid` (exit 1), or `inconclusive` (exit 1), and refusing invalid inputs (`_test.go`, in-repo mutant, identical mutant, missing `-expect`/`-expect-text`, or `-seed 0`) with exit code 2.

#### Scenario: Mutant detected via Go -overlay without modifying repository tree

- **WHEN** `ateam mutate` runs against a non-test `.go` file and an out-of-tree mutant that causes the named test to fail with the expected assertion
- **THEN** it prints `verdict: detection`, leaves the target file's SHA-256 unchanged, and exits with status 0

#### Scenario: Reach is judged on the changed lines only

- **WHEN** the named test passes in every mutant run and the mutant inserts or deletes lines in a function the test never runs, above code the test does run
- **THEN** only the original lines between the common leading and trailing lines of the two files count as changed, or the original line just below the insertion when the mutant only inserts, so the verdict is `invalid`, not `survivor`
- **AND** when the mutant has as many lines as the original, each line counts as changed only where it differs at the same position, so in-place edits in unreached functions on either side of a reached one still give `invalid`
