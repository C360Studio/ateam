# Tasks: after-closed-milestone-740

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Milestone reads (premise `internal/state/queuecheck.go:59-158`): GitHub `milestones?state=all&per_page=100` with `state` in the `--jq` projection; Gitea `milestones?state=all`, paging deduplicated by state and title so an open and a closed milestone sharing a title both count. `MilestoneCount` gains `State`. `SetForgeMilestones` keeps open milestones in `Items` and closed titles in a new `MilestoneSnapshot.Closed`, so `ComputeNextIn` (`internal/state/next.go:181`) and Q5/Q6 see only open ones. Accept: `TestGitHubMilestonesRead` and `TestGiteaMilestonesRead` assert the `state=all` request, an open and a closed milestone on separate pages, and that a failed read still returns an error.
- [ ] 2.2 Q7 (premise `internal/state/queuecheck.go:269-274`): match `After:` case-insensitively against open titles and `Closed`; message `matches no milestone, open or closed`. Accept: `TestComputeQueue` rows with literal findings for an open match, a closed match, a closed match in another case, and a title matching neither (reported); a failed read stays `milestones not read` with no Q7; a snapshot with no `Closed` (older cache) reports as today.
- [ ] 2.3 Spec delta applied in tests' citations; generated-check decision recorded (examples suffice: one membership test over two lists and one case rule); mutation evidence for the Q7 match and the open/closed split; `task verify` and `ateam doctor --check` green; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
