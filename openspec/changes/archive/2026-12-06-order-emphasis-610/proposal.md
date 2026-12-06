# Proposal: order-emphasis-610
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:ab9e87b0cace

## Track

`quick`: it changes the scenarios of one existing Requirement (`Shared computed next issue`) and adds none, touches one capability (`harness`), adds no command, flag, file or setting, and touches no gate file, boot path or durability path. The code is `internal/state/next.go` and its test.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. `Order:` accepts the same Markdown emphasis as `After:` and `Depends on:`** (recommended). `**Order:** #1 -> #2` and `_Order:_ #1 -> #2` read as an order, as `**After:** A` already does. The three line parsers share one pattern for the label, so they cannot drift apart again.
- **D2. An `Order:` line that would lose issues is refused whole, not read in part** (recommended). Today `Order: #1 > #2` reads as `#1` alone and `Order: #1, #2 and #3` as `#1, #2`. With this, a line whose issue list is followed by more `#n` on the same line reads as no order, so the milestone shows under `no order:`, and D3 stops `next` when a later milestone waits on it. Separators stay `->`, `→` and `,`. A link `[#1](url)` stays refused, as it is in `Depends on:` today. Alternative: also accept `>` and `and` as separators.
- **D3. A milestone an `After:` line waits on, with open issues and no readable order, stops `next`** (recommended). `ateam state next` names nothing with the reason `milestone has no order` (the reason `next --milestone` already gives) and names that milestone, instead of handing out the later milestone's first issue. Alternative: keep today's behaviour, where the later milestone goes first and the only sign is a `no order: A` line that pickup's `next=` does not show.

## Why

#610, from the 2026-12-03 whole-repository review: `**Order:** #1 -> #2` parses as no order, so milestone A drops out of the candidates and milestone B, whose description reads `After: A`, is handed out first (`computeNext` returned `Milestone:B Number:2 NoOrder:[A]`). The `After:` and `Depends on:` regexes already allow `[*_]*` after the colon; `Order:` does not.

## What Changes

1. `internal/state/next.go`: one label pattern for the three line parsers (D1); `parseOrder` refuses a line with an issue reference left after its list (D2); `earliestMilestone` returns `milestone has no order` naming the milestone when a candidate's `After:` names a milestone with open issues and no order (D3).
2. `openspec/specs/harness/spec.md` § Shared computed next issue: scenarios for emphasis, a refused spelling and the D3 stop.
3. `internal/state/next_test.go`: a table test of accepted and refused spellings with literal expected slices, and a `computeNext` case for D3.

## Scope & Non-Goals

- **In-bounds:** the three files above.
- **Non-goals:** a milestone with an unreadable order that no `After:` line names keeps today's behaviour (listed under `no order:`, never stops `next`); new separators (D2 alternative); `queue-check` findings; the board.

## Definition of Done

- Table test of accepted and refused `Order:` spellings with literal expected slices, the three parsers sharing one leniency; a `computeNext` test for D3; non-destructive mutation removing the `[*_]*` from the shared label pattern shows `detection`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
