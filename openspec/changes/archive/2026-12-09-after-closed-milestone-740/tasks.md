# Tasks: after-closed-milestone-740

## 1. Approval

- [x] 1.1 Owner approves the proposal: judged under hold-my-beer by codex (gpt-6-astra, medium), run judge-740-1796849487, at sha256:6e2fc6f96197, both options (a) (PR #773 ruling comment 7565484101).

## 2. Implementation

- [x] 2.1 Milestone reads (premise `internal/state/queuecheck.go:59-158`): GitHub `milestones?state=all&per_page=100` with `state` in the `--jq` projection; Gitea `milestones?state=all`, paging deduplicated by state and title so an open and a closed milestone sharing a title both count. `MilestoneCount` gains `State`. `SetForgeMilestones` keeps open milestones in `Items` and closed titles in a new `MilestoneSnapshot.Closed`, so `ComputeNextIn` (`internal/state/next.go:181`) and Q5/Q6 see only open ones. Accept: `TestGitHubMilestonesRead` and `TestGiteaMilestonesRead` assert the `state=all` request, an open and a closed milestone on separate pages, and that a failed read still returns an error.
  Done: `fetchGitHubMilestones`, `fetchGiteaMilestones`, `SetForgeMilestones`; `TestGitHubMilestonesRead`, `TestGiteaMilestonesRead` (page 2 holds an open B and a closed A sharing page 1's open A's title), `TestClosedMilestonesOnlySatisfyAfter` (closed A with no open issues and closed Old with 16 give no Q5/Q6, and `ComputeNextIn("Old")` is `no such milestone: Old`).
- [x] 2.2 Q7 (premise `internal/state/queuecheck.go:269-274`): match `After:` case-insensitively against open titles and `Closed`; message `matches no milestone, open or closed`. Accept: `TestComputeQueue` rows with literal findings for an open match, a closed match, a closed match in another case, and a title matching neither (reported); a failed read stays `milestones not read` with no Q7; a snapshot with no `Closed` (older cache) reports as today.
  Done: `computeQueue`; `TestComputeQueueRules` rows `Q7 miss: After names a closed milestone in another case` and `Q7 hit: After names neither an open nor a closed milestone`; the existing open-match rows and `TestQueueUnavailable` (failed read → `milestones not read`, no Q7) unchanged; older-cache case in `TestClosedMilestonesOnlySatisfyAfter`.
- [x] 2.3 Spec delta applied in tests' citations; generated-check decision recorded (examples suffice: one membership test over two lists and one case rule); mutation evidence for the Q7 match and the open/closed split; `task verify` and `ateam doctor --check` green; evidence recorded here.
  Evidence: new tests cite `harness / Queue health checks`. `task mutate:check` on `internal/state/queuecheck.go` (SHA-256 `97eaf241…ac08` unchanged after), every outcome `detection`: Q7 ignoring `Closed` (TestClosedMilestonesOnlySatisfyAfter, TestComputeQueueRules); case-sensitive closed match (TestComputeQueueRules); no open/closed split in `SetForgeMilestones` (TestClosedMilestonesOnlySatisfyAfter); Gitea dedupe by title only (TestGiteaMilestonesRead); GitHub `state=open` (TestGitHubMilestonesRead). Generated checks: not used; Q7 is one case-insensitive membership test over two title lists, and the rows cover open match, closed match in another case, a near-miss title with a closed list present, an absent `Closed` list, and a failed read. Not covered: a live Gitea server's `state=all` (fixture only).

## 3. Close

- [x] 3.1 After the approving review record (codex (gpt-6-astra, medium), APPROVE at 23ff967, PR #773 comment 7565799956): apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
