# Proposal: dangling-after-569
Approved-by:

## Track

`quick`: it changes one existing harness Requirement (*Queue health checks*) by one more advisory finding from a command adopters already run; it adds no Requirement, command, flag, setting or capability, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A milestone whose `After:` line names no open milestone is reported by `queue-check` and counted in `queue=`** (recommended). It shows as rule `Q7`, names the milestone and quotes the title its `After:` line gives. Like every other finding it is advice: nothing fails on it, and `ateam state next` is unchanged.
- **"Open milestone" means the forge's list of open milestones, matched without regard to case** (recommended). An `After:` naming an open milestone with no open issues left is not reported (that milestone is already reported as finished, `Q6`). The other option, matching only milestones that still hold open issues, would also report that case, which `next` already treats as satisfied.
- **Closing a milestone makes each `After:` line naming it a finding until someone removes or retargets the line** (recommended). A closed title and a renamed one look the same in the open list, and telling them apart costs a second forge read on every sync. The other option reads closed milestones too and stays quiet for a closed predecessor.
- **When the milestones list was not read, this rule is not checked**, as for `Q5` and `Q6`, and `queue=` already says `unavailable`.

## Why

#569 (split from #543 comment 2). v0.5.0's description read `After: v0.4.12 Whole-review follow-ups`, the old title of what is now v0.4.13. No open milestone had that title, so v0.5.0 counted as a root in `earliestMilestone`, `ateam state next` reported `none (milestone order ambiguous)`, and neither `next` nor `queue-check` named the dangling line.

## What Changes

1. `internal/state/queuecheck.go`: rule `Q7` in `computeQueue`, read from the milestone description the open issue cards carry (lowest-numbered card, as `next` reads it) and `parseAfter`, checked against the milestones snapshot.
2. `cmd/ateam/main.go` usage line and `docs/daily-use.md` § 4 name the new finding.
3. Harness spec: *Queue health checks* gains the finding and one scenario.

## Scope & Non-Goals

- **In-bounds:** the files above, `internal/state/queuecheck_test.go`, this change's spec delta.
- **Non-goals:** any change to `ateam state next` or its `none` reasons; reading closed milestones; the preflight skill's one-line summary of queue findings; fixing any `After:` line on the live forge.

## Definition of Done

- `TestComputeQueueRules` rows: a dangling `After:` (reported, quoting the title), one naming an open milestone in another case (not reported), one naming an open milestone with no open issues (not reported), no `After:` line (not reported); `TestQueueUnavailable` shows no `Q7` without a milestones read. `task mutate:check` `detection` for dropping the case-insensitive match and for dropping the rule.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
