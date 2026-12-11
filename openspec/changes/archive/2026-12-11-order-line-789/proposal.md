# Proposal: order-line-789
Approved-by: cglusky (2026-12-11) sha256:0adc85b0c7d0
Judged-by: codex (gpt-6.2-astra, medium) sha256:0adc85b0c7d0

## Track

`quick`: no design trigger applies. The change adds no Requirement (it adds scenarios to two existing `harness` Requirements, *Shared computed next issue* and *Queue health checks*), touches one capability, adds no exported surface (`internal/state` only), and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Which `Order:` line counts** (recommended (a)). (a) A line that starts with `Order:` (after spaces, a `-`/`*` list marker or emphasis) wins over an `Order:` inside prose; a prose `Order:` counts only when no line starts with one, so descriptions like `Optional work, ahead of v0.4.7. Order: #418 -> #416` keep working; a line quoted with `>` never counts. Milestone 39 reads the same as today: its quoted owner words (`"… Order: #778 -> #779, …"`) sit inside prose. (b) The last `Order:` wins: milestone 39 would follow the quoted, stale `#778 -> #779` today. (c) Only a line starting with `Order:` counts: an adopter whose order closes a prose line would silently lose its order.
- **Two different orders at the counting rank** (recommended (a)). (a) When two counted `Order:` lines list different issues, `next` refuses to pick one: the milestone is listed under `no order:`, nothing from it is named, and `queue-check` reports it quoting both lists. The same list written twice is not a conflict. (b) The first wins, as today, with only a `queue-check` finding: `next` would still follow a possibly stale order.
- **`After:` lines** (recommended (a)). (a) A `>`-quoted `After:` line stops counting; the first remaining one still wins, and `queue-check` reports a description whose `After:` lines name different titles. On landing, milestone 34 is reported once: its three log lines (`After: line moved to v0.6.1 by claude …`) read as `After:` lines; rewording them (for example `The After: line was moved …`) clears it. (b) Refuse like `Order:`: milestone 34 would lose its `After:` today, making the milestone order ambiguous and stopping `next` until it is reworded. (c) Leave `After:` alone.

## Why

#789: `parseOrder` (`internal/state/next.go`) takes the first `Order:` match anywhere in a milestone description, and `parseAfter` the first `After:` line, `>`-quoted included. A quoted or changelogged older order above the current one wins, and `next` and `queue-check` follow it without a warning. The 2026-12-11 prepare run worked around it by moving milestone 39's lines to the top.

## What Changes

1. `internal/state/next.go`: `parseOrder` ranks line-leading over prose matches, skips `>` lines, and reports a conflict; `afterLineRE` drops `>` from its prefix.
2. `internal/state/queuecheck.go`: findings for conflicting `Order:` lists and differing `After:` titles.
3. `internal/state/next_test.go`, `queuecheck_test.go`: literal-description tests, including #789's reproduction; mutation evidence.
4. Spec delta: scenarios under the two Requirements above.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** `Depends on:` lines (all of them already count); editing milestone descriptions (milestone 34's rewording is the owner's); no new flag or setting.

## Definition of Done

- #789's reproduction names #2; milestone 39's current description still yields `#778 -> #779 -> #784 -> #782 -> #789`; two conflicting counted orders put the milestone under `no order:` with a `queue-check` finding.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
