# Proposal: dangling-after-569
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:6c8fff431caa

## Track

`quick`: it changes one existing harness Requirement (*Queue health checks*) by one more advisory finding from a command adopters already run; it adds no Requirement, command, flag, setting or capability, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Each open milestone whose `After:` line names no open milestone is reported by `queue-check` and counted in `queue=`, whether or not it still holds open issues** (recommended). It shows as rule `Q7`, names the milestone and quotes the title its `After:` line gives. To see every open milestone's `After:` line, the milestones read the sync already makes keeps each description, not only its title and counts. Like every other finding it is advice: nothing fails on it, and `ateam state next` is unchanged. The other option checks only milestones that still hold an open issue, reading the description from those issues; an open milestone with none left would then never get `Q7`.
- **"Open milestone" means the forge's list of open milestones, matched without regard to case** (recommended). An `After:` naming an open milestone with no open issues left is not reported (that milestone is already reported as finished, `Q6`). The other option, matching only milestones that still hold open issues, would also report that case, which `next` already treats as satisfied.
- **Closing a milestone makes each `After:` line naming it a finding until someone removes or retargets the line** (recommended). A closed title and a renamed one look the same in the open list, and telling them apart costs a second forge read on every sync. The other option reads closed milestones too and stays quiet for a closed predecessor.
- **When the milestones list was not read, this rule is not checked**, as for `Q5` and `Q6`, and `queue=` already says `unavailable`.

## Why

#569 (split from #543 comment 2). v0.5.0's description read `After: v0.4.12 Whole-review follow-ups`, the old title of what is now v0.4.13. No open milestone had that title, so v0.5.0 counted as a root in `earliestMilestone`, `ateam state next` reported `none (milestone order ambiguous)`, and neither `next` nor `queue-check` named the dangling line.

## What Changes

1. `internal/state/queuecheck.go`: `MilestoneCount` keeps the milestone's `description` (the GitHub read asks `gh` for it; the Gitea API already returns it); rule `Q7` in `computeQueue` runs `parseAfter` on each snapshot milestone's description and checks the title against the snapshot's titles. A cache synced before this change holds no descriptions, so `Q7` stays silent until the next sync.
2. `cmd/ateam/main.go` usage line and `docs/daily-use.md` § 4 name the new finding.
3. Harness spec: *Queue health checks* gains the finding and one scenario.

## Scope & Non-Goals

- **In-bounds:** the files above, `internal/state/queuecheck_test.go`, this change's spec delta.
- **Non-goals:** any change to `ateam state next`, its `none` reasons or where it reads descriptions; reading closed milestones; the preflight skill's one-line summary of queue findings; fixing any `After:` line on the live forge.

## Definition of Done

- `TestComputeQueueRules` rows: a dangling `After:` (reported, quoting the title), the same on an open milestone with no open issues (reported, beside its `Q6`), one naming an open milestone in another case (not reported), one naming an open milestone with no open issues (not reported), no `After:` line (not reported); `TestGitHubMilestonesRead` and `TestGiteaMilestonesRead` keep a description from each forge; `TestQueueUnavailable` shows no `Q7` without a milestones read. `task mutate:check` `detection` for dropping the case-insensitive match and for dropping the rule.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
