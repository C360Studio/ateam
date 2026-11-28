# Proposal: bot-author-gate-456
Approved-by: Coby Leuschke (2026-11-28) sha256:e45b565ff32f

## Track

`design`: it touches a gate file (`internal/review/gate.go`) and adds a `model-review` Requirement. Detail and options: `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A pull request opened by a bot account is excused only from naming who implemented it (D1).** Today a bot-authored pull request also skips the reviewer-strength check and the different-agent rule, even when its description names an implementing agent, so an agent working through an app token can be reviewed by any model. After this change, once the description names an implementing agent, every check applies to it as it does to a person's pull request. A dependency bot's pull request, which names no implementing agent, still merges with only a review.
- **When a bot's pull request names no implementer, the merge check says the strength check did not run (D2).** Today it prints nothing, so a passing result looks the same as a checked one. After this change it prints one line saying so.
- **The rule goes in a new spec Requirement rather than the long merge-gate one other gate-file fixes edit (D3).**

## Why

#456, from the whole-repository review at `review/whole/2026-11-28-7629666`: author type `Bot` turns off the `implemented-by:` requirement, the strength comparison and `cross_provider` together (`internal/review/gate.go:565,576,600`), and no spec, protocol or doc names the exemption. Reproduced: bot author, `implemented-by: claude (opus, high)`, `reviewed-by: claude (haiku, low)`, `cross_provider: true`: exit 0, no strength line. The existing `bot author` test (`gate_test.go:634`) runs without a policy, so it cannot show this.

## What Changes

1. `reviewLines` (`internal/review/gate.go`) excuses a bot author only from a missing `implemented-by:` line; a line that is there gets the format findings, the strength comparison and `cross_provider`.
2. A bot pull request with no line prints `strength: skipped` under a policy.
3. Tests: an in-process table over bot or not, line or none, policy or none, `cross_provider` on or off.
4. `model-review` spec: ADDED *Bot-authored pull requests*.

## Scope & Non-Goals

- **In-bounds:** `internal/review/gate.go`, `internal/review/gate_test.go`, the spec delta.
- **Non-goals:** a list of exempt bot logins in the policy (design Risks); every-implementing-run reading (#455, PR #500, which this builds on), quoted records (#457), the record's run against the line (#467), `gate-files.sh` coverage (#466); the dormant `ateam review check` path (#477).

## Definition of Done

- The #456 reproduction fails the merge check naming the weaker reviewer and, under `cross_provider`, the reused agent; each new branch shown able to fail by a non-destructive mutation (`detection`).
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule; the owner's `gate-change-approved` on the final head.
