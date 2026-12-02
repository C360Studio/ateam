# Tasks: milestone-prefix-577

## 1. Approval

- [ ] 1.1 Owner (or a judge under hold-my-beer) approves the proposal and design.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1–D3 `internal/state/next.go:117-121,186-188,267-278`: `ComputeNextIn` passes the active forge's open-milestone titles (`st.ForgeMilestones`, `queuecheck.go:29-35`) to `computeNextIn`; `scopedMilestone` resolves a whole title case-insensitively over listed and card titles, else a case-sensitive `value + " "` prefix of exactly one, else `no such milestone: <value>` or `ambiguous milestone: <value> matches "<t1>", "<t2>"`; a resolved title with no open issue card keeps `no open issue in milestone`. Accept: `TestComputeNextScopedToMilestone` (`next_test.go:145`) rows per proposal § Definition of Done, its `an unknown title` row now `no such milestone: v9`; `task mutate:check` `detection` with the space dropped from the prefix test.
- [ ] 2.2 D3 `cmd/ateam/main.go:515-544`: exit 1 when the reason starts with either new reason; flag help (`:518`) names the prefix. Accept: a CLI test with a seeded synced cache that `--milestone nope` and an ambiguous prefix exit 1 and print the reason; `task mutate:check` `detection` with the exit left at 0.
- [ ] 2.3 Spec delta: MODIFIED *Milestone-scoped next issue*; `task spec:check`, `task test:spec`.
- [ ] 2.4 `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` output in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
