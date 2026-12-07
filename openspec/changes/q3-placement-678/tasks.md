# Tasks: q3-placement-678

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D2: one unexported helper reports whether a recorded line is a placement record for a milestone: text after its first `:`, trimmed of spaces, `*` and `_`, starts (ignoring case) with `placed in `, `placed on `, `placed at ` or `scheduled in `, and the line contains the milestone title's first word as a whole word, ignoring case; an empty milestone gives false. Accept: a table test, expected values written by hand: the #508 line with `v0.4.17 Cleanup` true; `Owner ruling (2026-11-27): placed on v0.4.7 at the front …` with `v0.4.7 Review loop follow-ups` true; `**Owner decision 2026-11-24:** Scheduled in milestone v0.4.5 …` with `v0.4.5 Adopter quality lessons` true; the #508 line with `v0.4.18 Coordinator and hosts` false; `Ruling: placed on hold until the gate lands` with `v0.4.17 Cleanup` false; `Decision: use Gitea v1 issues` false; any line with an empty milestone false.
- [ ] 2.2 D1/D3: `extractDecisionSummary` (premise: `internal/state/forge.go:875`, returns the first line `findDecisionLine` matches, newest comment first) returns the first non-placement line scanning comments newest first, then the body, then a `decision:` label, else the first placement record in the same order. The issue's milestone title reaches it from `mapForgeItemToCard` (premise: `forge.go:823-825`, `ms` already holds `it.Milestone.Title`). Accept: fixtures copied verbatim from the forge: #508's one comment gives its placement line; #476's `Note (recorded by claude, 2026-12-02): …` then placement comment gives the placement line; #477's `Milestone placement only, 2026-12-03, …` comment alone gives `""`; a placement comment newer than a `Ruling: keep the cap` comment gives `Ruling: keep the cap`; one comment holding the #508 line then `Ruling: keep the cap` gives `Ruling: keep the cap`. Mutation returning the first match regardless of placement gives `detection`.
- [ ] 2.3 Q3 (premise: `internal/state/queuecheck.go:241`, any non-empty decision fires): skip a card whose decision is a placement record for its milestone. Accept: in `TestRecordedDecisionFeedsQueueCheck`, a `status:needs-decision` card in `v0.4.17 Cleanup` built from #508's comment gives no Q3 finding; the same card with an older `Ruling: keep the cap` comment gives Q3 naming that ruling; the #477 fixture gives none; the session-start summary (`BuildPickupSummary`) still lists #508's placement line. Mutation removing the Q3 skip gives `detection`.
- [ ] 2.4 Spec delta; `task verify` and `ateam doctor --check` green; evidence recorded here. Generated checks: not needed (a prefix test, a word test and a two-pass ordering over a list; the examples cover each placement form, emphasis, case, wrong and empty milestone, same-comment and older-comment rulings, and the three real fixtures). Gate files changed: none.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
