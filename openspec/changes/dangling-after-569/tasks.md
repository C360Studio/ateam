# Tasks: dangling-after-569

## 1. Approval

- [ ] 1.1 Owner (or a judge under hold-my-beer) approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Rule (premise `internal/state/queuecheck.go:23-27,59-79,113-147,170-178,210-268`, `internal/state/next.go:74-81,233-260`): add `Description string` (`json:"description,omitempty"`) to `MilestoneCount`; the GitHub `--jq` selects `{title, description, open_issues, closed_issues}`; add `QueueDanglingAfter = "Q7"`; in the existing loop over the sorted snapshot, for each milestone whose `parseAfter(Description)` title matches no snapshot title under `strings.EqualFold`, append a finding naming the milestone and quoting the title. Accept: the `TestComputeQueueRules`, milestones-read and `TestQueueUnavailable` assertions in proposal § Definition of Done, including an open milestone with zero open issues and `After: Missing`; `task mutate:check` `detection` with `EqualFold` replaced by `==`, with the append removed, and with `description` dropped from the GitHub `--jq`.
- [ ] 2.2 Surfaces (premise `cmd/ateam/main.go:186`, `docs/daily-use.md:22`): name the finding in the `queue-check` usage line and in the Q1-Q6 list. Accept: `task verify` green.
- [ ] 2.3 Spec delta: *Queue health checks* MODIFIED with the finding and the scenario *An After: line naming no open milestone*. Accept: `task spec:check`, `task test:spec`.
- [ ] 2.4 `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` output in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
