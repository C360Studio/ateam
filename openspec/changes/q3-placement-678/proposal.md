# Proposal: q3-placement-678
Approved-by:

## Track

`quick`: one existing `harness` Requirement changes in place; no new Requirement, exported surface, boot path, durability behaviour or gate file.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A milestone placement note stops counting as a decision anywhere** (D1, recommended (a)). When an issue's newest dated owner line only says where the issue was placed or scheduled, the reader skips it and keeps looking at older lines and comments. So `queue-check` no longer reports a `status:needs-decision` issue as decided because someone placed it in a milestone, and the session-start "Recent decisions" list stops showing placement notes (today all five entries it shows are placements). Option (b) skips placement notes only for `queue-check` and keeps them in "Recent decisions", at the cost of a second flag on every cached card.
- **What counts as a placement note** (D2, recommended (a)). A matched line whose text after its first colon starts with `placed ` or `scheduled in ` (ignoring case and `*`/`_` emphasis), the two forms 30+ forge comments since 2026-11-01 use. A ruling that places an issue and decides its question on the same line is read as a placement, so it must put the decision on its own `Decision:` line. Option (b) also skips lines mentioning a milestone anywhere, which would hide rulings such as "keep the cap until v0.5.0".

## Why

#678: in the v0.4.16 run, Q3 reported a `status:needs-decision` issue as decided because of a milestone placement note. The reader treats any `Owner decision <date>` line as a ruling, and placement notes use exactly that form (`Owner decision 2026-12-03 (recorded by claude on the owner's approval): placed in v0.4.17 Cleanup.`). `TestFindDecisionLineGrammar` (`internal/state/forge_test.go:684`) asserts today that `Owner decision 2026-11-26: placed in v0.4.7` is a decision, which is the reproduction.

## What Changes

1. `internal/state/forge.go` `findDecisionLine`: skip a matched line that is a placement note (D2) and keep scanning.
2. `internal/state/forge_test.go`: grammar cases for placement forms (skipped) and a placement line followed by a real ruling (the ruling wins); a queue-check case where a needs-decision issue's newest comment is a placement and an older one is not a decision.
3. The `harness` Requirement *Recorded decision lines* gains the rule and a scenario.

## Scope & Non-Goals

- **In-bounds:** the files above and this change's spec delta.
- **Non-goals:** how coordinators or judges word placement notes; the `decision:` label path; Q1, Q2 and Q4–Q7; the cached-decision reconciliation from #479.

## Definition of Done

- The new cases fail against today's code and pass after (`task mutate:check`, `detection`).
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
