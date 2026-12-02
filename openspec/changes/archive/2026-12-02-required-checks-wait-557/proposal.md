# Proposal: required-checks-wait-557
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:a76c569e285a

## Track

`quick`: it adds no Requirement (it extends the scenario *Review is requested only on green required checks* under *Optional coordinator role*), touches one capability (`harness`), adds no exported surface (one sentence of the shipped developer contract changes; no command, flag or file is added), and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The developer contract names the wait before a `ready` handoff: `gh pr checks <n> --watch --required`** (recommended). On Gitea it names the head commit's statuses for the contexts branch protection requires, the wording coordinate step 3 already uses. It also says not to wait on every check, because ateam's own informational statuses stay `pending` until after the handoff that wait is gating. After this, a developer that follows the contract waits only on `Required` (and `Gate files`, `Merge check` once they report) and hands off as soon as they settle, with no nudge. The other option, from the issue, is to stop posting `ateam/review-record` as `pending` before the `ready` handoff (`internal/state/commitstatus.go:176`). It is a code change, and it leaves the same hang on `ateam/handoff`, which is also posted `pending` whenever the handoff is behind the head (`commitstatus.go:161`).
- **The informational statuses are not changed.** `ateam/proposal`, `ateam/handoff` and `ateam/review-record` keep posting `pending` as #302 defined them.
- **The command lists only required checks that have reported**, so the contract says a required check missing from its output has not passed yet. This is the same caveat coordinate step 3 states for the coordinator's read.

## Why

#557: the contract says "while one is still running, wait for it" without a command, so developer runs wait with `gh pr checks <n> --watch`, which also waits on `ateam/review-record`. That status stays `pending` until the review the `ready` handoff requests, so the wait cannot end on its own (semsource PR #526, 2026-12-02, needed a manual nudge). Whether it hangs depends on whether the status is posted before `--watch` reads the checks.

## What Changes

1. `.agents/contracts/developer.md` and its copy `developerContract` (`internal/bootstrap/review.go:17`): the wait sentence names the command, the Gitea equivalent and the not-yet-reported caveat, and warns against waiting on every check.
2. Harness spec: one `AND` line in the scenario above, with its shipped-text literal in `TestInitShipsReviewOnGreenChecks`.

## Scope & Non-Goals

- **In-bounds:** the two copies above, `internal/bootstrap/coordinator_test.go`, this change's spec delta.
- **Non-goals:** the commit-status code (`internal/state/commitstatus.go`, `cmd/ateam/reviewlaunch.go`); coordinate step 3, which already reads `--required`; the protocol's § 2 step 5 and the handoff skill, which name no wait; the coordinator's launch prompt template, which the contract it points at now covers.

## Definition of Done

- The shipped-text test asserts the new sentence in the shipped developer contract; a non-destructive mutation of the template string shows `detection`; parity keeps the repo file equal to the template.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
