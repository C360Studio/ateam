# Proposal: named-milestone-route-543
Approved-by:

## Track

`design`: it adds exported surface reachable from an adopting repository (a `--milestone` flag on `ateam state next`, and a non-zero exit for arguments it used to ignore) and adds two Requirements to `harness`. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **You can ask what comes next in one milestone by its title** (D1). When you name a milestone, the next issue comes from that milestone's order even while another milestone is first in line, or the milestone order is ambiguous. A milestone you name that has open issues and no order says so instead of naming an issue. Milestones are named by title, not by number.
- **The next command refuses arguments it does not know** (D2). A mistyped option exits with a usage error instead of silently printing the whole queue's next issue. Asking it for help prints the usage and succeeds.
- **A coordinator asked to work on a milestone with no order asks for one** (D3). It sends the missing order to you, or to a judge while hold-my-beer is on, as a milestone-order question, and never works on another milestone's issue in its place.
- **A judge ruling on milestone order or a label records that there is nothing to compare** (D4). Its ruling says the comparison does not apply, since it rules on no developer or reviewer run, and records its own run as it already does.
- **A judge that changes a milestone order checks that the queue still has one first milestone** (D5). After its edit it runs the next command; when that reports the order ambiguous or circular, it fixes the "after" lines so one milestone comes first, and quotes the old and new lines. This folds in the first two comments on #543.

## Why

#543: during the v0.4.12 coordinate run the owner named a milestone with no `Order:` line. `ateam state next` could not be scoped to it and ignored `-milestone` and `--help`; the coordinate skill had no step for a named milestone without an order; the judge contract required a compare for a ruling that covered no run. A later order ruling then left two root milestones and `next` reported `none (milestone order ambiguous)`.

## What Changes

1. `internal/state/next.go` and `cmd/ateam/main.go` (`runStateNext`, `stateUsage`): D1, D2.
2. `.agents/skills/coordinate/SKILL.md` step 1 and its template: D3.
3. `.agents/contracts/judge.md` and its template: D4, D5.
4. Harness spec: two new Requirements, one for the scoped `next`, one for the coordinate and judge text.

## Scope & Non-Goals

- **In-bounds:** the files above, their tests, and this change's spec delta.
- **Shared with in-flight work:** `.agents/skills/coordinate/SKILL.md` and `internal/bootstrap/templates.go` (#541, PR #562 edits steps 2 and 4 and Hold-my-beer; this edits step 1 only); `internal/bootstrap/coordinator_test.go` (PR #560, #562; this adds a new test function). The new Requirements avoid *Optional coordinator role*, which #541 and #557 both modify.
- **Proposed splits, filed as issues after approval:** `queue-check` flags an `After:` naming no open milestone (#543 comment 2); `spec:check` fails an unticked task in an archive the PR adds (comment 4); coordinate step 3 releases a gate-file PR once the owner's approval names its live head (comment 5, after #541).
- **Non-goals:** milestone numbers in the cache; other `ateam state` subcommands' argument handling; the coordinator contract text.

## Definition of Done

- Table tests on the milestone-scoped walk (ordered, unordered, unknown title, ambiguous global order); a CLI test for an unknown flag and a positional argument; shipped-text tests for D3–D5. `task mutate:check` `detection` on the scope and the no-order reason.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
