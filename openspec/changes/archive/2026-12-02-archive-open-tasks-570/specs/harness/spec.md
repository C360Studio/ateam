# Delta: harness

## MODIFIED Requirements

### Requirement: OpenSpec queue and stray Hold detection

`ateam state spec-queue` SHALL scan `openspec/changes/*/tasks.md` and report open-task holds (`Hold:`) and caveats (`WONTDO`, `HALT`, `RED`, `BLOCKED`, `OPEN-Q`). `ateam state spec-check` SHALL exit 1 on a `Hold:` below a file's first `## ` heading outside every task block, a stale in-flight `Approved-by:` digest, or an open task in a change archived since the base, and exit 2 on an unreadable or invalid-UTF-8 `tasks.md`. Truncated caveat text SHALL remain valid UTF-8.

#### Scenario: Stray Hold below heading

- **WHEN** an in-flight change's `tasks.md` has `Hold: waiting on #12` in a paragraph outside any `- [ ]` or `- [x]` task block below `## 1. Tasks`
- **THEN** `ateam state spec-check` reports `<path>:<line>:` and exits non-zero

#### Scenario: Multibyte text at the display cut

- **WHEN** a caveat's or hold's text crosses the 104-byte display limit
- **THEN** the displayed text ends before any split multibyte character or partial word (truncating on a word boundary with `…`), is valid UTF-8, and renders a single `Hold:` prefix derived from the captured hold text without re-prefixing the task's leading word or number

#### Scenario: Completed unarchived OpenSpec change

- **WHEN** a change directory remains under `openspec/changes/<id>` with all tasks completed (`N/N`, `N > 0`) and zero caveats
- **THEN** `ateam state spec-queue` prints `done, not archived — move openspec/changes/<id> to openspec/changes/archive/<date>-<id>` instead of `ok`, `BuildPickupSummary` lists it separately under `OpenSpec completed changes (done, not archived)` rather than `OpenSpec in-flight changes`, and `ateam doctor` emits a warning naming the unarchived change

#### Scenario: Proposal awaiting owner approval

- **WHEN** a change's `proposal.md` has an empty `Approved-by:` line and its first open task carries `Hold: OPEN-Q proposal awaits owner approval`, every other task being done
- **THEN** `ateam state spec-queue` reports the change with an empty `approved_by`, flags the hold rather than printing `done, not archived`, and prints the current digest `sha256:<12 hex>` of `proposal.md` (without the `Approved-by:` line) and `design.md`
- **AND** once the owner fills `Approved-by: <name> (<YYYY-MM-DD>) sha256:<12 hex>` and removes the hold, `approved_by` carries that value and the change is labelled `approved`; an `Approved-by:` line inside a code fence is not the header

#### Scenario: Stale approval

- **WHEN** an in-flight change's `proposal.md` or `design.md` changes after its `Approved-by:` line was filled with a digest, or a `design.md` is added
- **THEN** `ateam state spec-check` exits 1 naming the changed file, the last commit that touched it or `uncommitted`, and the current digest, and `ateam state spec-queue` labels the change `stale approval`
- **AND** filling the line with the current digest, removing the hold, and moving the change to `openspec/changes/archive/` leave the digest unchanged

#### Scenario: Approval without a digest

- **WHEN** an in-flight change's `Approved-by:` is filled without a `sha256:` token
- **THEN** `ateam state spec-check` prints a warning labelling the change `approval unbound` and still exits 0, and a change under `archive/` is never checked

#### Scenario: Proposal over one page

- **WHEN** a change's `proposal.md` has 61 or more lines
- **THEN** `ateam state spec-check` prints `warning: openspec/changes/<id>/proposal.md has <n> lines, over the one-page limit of 60` and still exits 0; at 60 lines it prints no warning

#### Scenario: Strict validation names what passed

- **WHEN** `ateam state spec-check` finds `node_modules/.bin/openspec` or `openspec` on `PATH` and `openspec validate --all --strict` exits 0
- **THEN** it prints `openspec: strict ok (<resolved path>, <version>, <n> changes)`, where `<version>` is the first line of `openspec --version` or `version unknown`, and `<n>` counts the in-flight changes
- **AND** when no validator is found it prints the skip notice and no `strict ok` line, and when validation fails it exits 1 with the validator's output and no `strict ok` line

#### Scenario: Open task in a change archived since the base

- **WHEN** the diff from the merge base of the base and `HEAD` adds `openspec/changes/archive/<dir>/tasks.md` with an open `- [ ]` task at line `<n>`
- **THEN** `ateam state spec-check` prints `openspec/changes/archive/<dir>/tasks.md:<n>: open task in a change archived since <base>` and exits 1
- **AND** a `- [~]` task, a `tasks.md` already archived at the merge base, and an archive the diff deletes are not checked, and with no resolvable base it prints `archived tasks: not checked` and the check does not fail
