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

#### Scenario: Approval without a name

- **WHEN** an in-flight change's `Approved-by:` holds only `sha256:<current digest>`
- **THEN** `ateam state spec-check` exits 1 naming the change and `Approved-by: names no approver`, and `ateam state spec-queue` labels the change `approval unnamed`, never `approved`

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

### Requirement: Whole-repository review marker

`ateam review whole --at <sha>` SHALL record a whole-repository review as an annotated `review/whole/<date>-<short sha>` tag at a default-branch commit and push it to `origin` unless `--no-push` is given. `ateam state pickup` SHALL print `since-review=` with the first-parent commits and diff lines from the newest such tag to the default branch's remote tip, `never` without one, or `unknown` when git cannot list that history, and SHALL never fail on it.

#### Scenario: No review recorded

- **WHEN** a repository has no `review/whole/` tag
- **THEN** the pickup line shows `since-review=never` and pickup exits 0
- **AND** when `git rev-list` fails on the remote tip, the pickup line shows `since-review=unknown`, never `never`

#### Scenario: Commits and lines since the newest review

- **WHEN** a `review/whole/` tag points at a default-branch commit and two first-parent commits adding 3 lines and deleting 1 follow it on the remote tip
- **THEN** the pickup line shows `since-review=2 commits, +3/-1 lines` with the tag's date
- **AND** with two tags, the counts start from the one latest in first-parent history

#### Scenario: Recording a review

- **WHEN** `ateam review whole --at <sha> --no-push` runs on a default-branch commit
- **THEN** it creates the annotated tag at `<sha>` and leaves `origin` unchanged
- **AND** a commit not on the default branch is refused with a non-zero exit and no tag

### Requirement: Shared computed next issue

`ateam state next` SHALL name the first issue in the earliest open milestone's `Order:` line that is open, has no open `Depends on:` issue, carries neither `status:needs-decision` nor `status:blocked`, and is not claimed by an open PR, printing why each earlier issue was skipped. It SHALL name nothing, with a reason, when that milestone, a milestone it waits on, or the dependencies cannot be determined, and never an issue no `Order:` line places. Pickup SHALL show `next=` from the cache.

#### Scenario: Claimed and dependent issues are skipped

- **WHEN** the earliest milestone's description reads `Order: #1 -> #2 -> #3`, an open PR body says `Closes #1`, and #2 has a comment `Depends on: #1`
- **THEN** `ateam state next` names #3, with #1 skipped as claimed and #2 skipped as waiting on #1

#### Scenario: Claims by URL, by repository, and on an epic-labelled PR

- **WHEN** the earliest milestone's description reads `Order: #1 -> #2 -> #3 -> #4`, one open PR labelled `type:epic` says `Closes #1`, another says `Closes https://github.com/o/r/issues/2` from repository `o/r`, and a third says `Fixes other/repo#3`
- **THEN** #1 and #2 are skipped as claimed, since a URL claims only when its host and `<owner>/<repo>` are the PR's own and `<owner>/<repo>#n` only on the PR's own host, #3 is named, and no PR is listed as an unplaced issue whatever its labels

#### Scenario: Milestone order follows After lines

- **WHEN** milestone B's description reads `After: A` and A has an open issue in its `Order:` line
- **THEN** the next issue comes from A, and none comes from B while A has an open ordered issue

#### Scenario: The order cannot be determined

- **WHEN** two open milestones with `Order:` lines both lack an `After:` line naming an open milestone
- **THEN** the pickup line shows `next=none (milestone order ambiguous)` and pickup exits 0

#### Scenario: Unplaced issues are listed, never named

- **WHEN** an open issue has no milestone, or is in a milestone but absent from its `Order:` line
- **THEN** `ateam state next` lists it as unplaced and never names it next

#### Scenario: Emphasised Order line

- **WHEN** milestone A's description reads `**Order:** #1 -> #2` and milestone B's reads `After: A` and `Order: #3`
- **THEN** `ateam state next` names #1 from A

#### Scenario: A lossy Order line is refused

- **WHEN** a milestone's description reads `Order: #1 > #2` or `Order: #1, #2 and #3`
- **THEN** the milestone is listed under `no order:` and none of its issues is named next

#### Scenario: A milestone waited on has no order

- **WHEN** milestone A has open issues and no readable `Order:` line, and milestone B's description reads `After: A` and `Order: #3`
- **THEN** `ateam state next` names nothing, with the reason `milestone has no order` and milestone A

### Requirement: Milestone-scoped next issue

`ateam state next --milestone <value>` SHALL apply the next-issue rules, whatever any `After:` line says, to the open milestone titled `<value>`, compared case-insensitively, or else to the one whose title starts with `<value>` and a space. When none or several match, it SHALL name no issue and exit 1. It SHALL name nothing, with the reason `milestone has no order`, when that milestone has open issues and no `Order:` line. Any argument `next` does not define SHALL exit 2 with usage on stderr.

#### Scenario: A named milestone is walked on its own

- **WHEN** two ordered milestones A and B leave the order ambiguous and `ateam state next --milestone b` runs
- **THEN** it names B's first startable issue, matching the title case-insensitively, and exits 0

#### Scenario: A named milestone without an order

- **WHEN** milestone B has open issues and no `Order:` line and `ateam state next --milestone B` runs
- **THEN** it prints `next: none (milestone has no order)`, names no issue, and exits 0

#### Scenario: An unknown argument fails

- **WHEN** `ateam state next --bogus` or `ateam state next extra` runs
- **THEN** it exits 2 with usage on stderr and prints no next issue, while `--help` prints usage and exits 0

#### Scenario: A unique title prefix resolves

- **WHEN** the open milestones are `v0.4.13 Review` and `v0.4.1 fixes` and `ateam state next --milestone v0.4.13` runs
- **THEN** it prints `milestone: v0.4.13 Review` and walks that milestone, and `--milestone v0.4.1` resolves to `v0.4.1 fixes` only
- **AND** `--milestone V0.4.13` resolves to `v0.4.13 Review` as `v0.4.13` does

#### Scenario: An unknown milestone is an error

- **WHEN** no open milestone's title is `nope` or starts with `nope ` and `ateam state next --milestone nope` runs
- **THEN** it prints `next: none (no such milestone: nope)` and exits 1

#### Scenario: An ambiguous prefix is an error

- **WHEN** the open milestones are `v1 a` and `v1 b` and `ateam state next --milestone v1` runs
- **THEN** it prints a reason starting `ambiguous milestone: v1` that names both titles, and exits 1

#### Scenario: An open milestone with no open issue

- **WHEN** the synced open-milestones list holds `A` and no open issue is in `A`, and `ateam state next --milestone A` runs
- **THEN** it prints `next: none (no open issue in milestone)` and exits 0


### Requirement: Session start takes the writer lease from the lease itself

Session-start SHALL decide whether another writer is active from the cached writer lease, never from rendered text, and SHALL print the different-writer warning from the same decision. A lease from another host, another PID namespace, or no host, within the writer lease TTL, SHALL count as another writer without a PID check. When another writer is active, session-start SHALL NOT write the writer lease, and before-prompt and turn-end SHALL NOT refresh it.

#### Scenario: Cached text carrying the warning

- **WHEN** a cached decision or handoff field holds the different-writer warning text on its own line and no other writer is active
- **THEN** session-start writes the writer lease

#### Scenario: Recent lease from elsewhere

- **WHEN** another session's lease within the TTL names another host or PID namespace, whatever its PID's status here
- **THEN** session-start prints the warning, and that lease stays in place through session-start, before-prompt and turn-end

#### Scenario: Old lease from elsewhere

- **WHEN** another session's lease past the TTL names another host or PID namespace
- **THEN** session-start prints no warning and writes the writer lease

#### Scenario: Unreadable lease

- **WHEN** `.ateam/writer.json` cannot be read or decoded, with or without an existing state cache
- **THEN** session-start and pickup print `WARNING: writer lease unreadable: <error>` and exit 0, and session-start still writes the writer lease as it would with no lease
