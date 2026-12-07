# Tasks: q3-placement-678

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1/D2: `findDecisionLine` skips a matched line whose text after its first `:`, trimmed of spaces, `*` and `_`, starts (ignoring case) with `placed ` or `scheduled in `, and continues scanning (premise: `internal/state/forge.go:897`, any matched line returns at once). Accept: in `TestFindDecisionLineGrammar`, `Owner decision 2026-11-26: placed in v0.4.7`, `Owner ruling (2026-11-27): placed on v0.4.7 at the front`, `**Owner decision 2026-11-24:** Scheduled in milestone v0.4.5` and `Decision: placed in v0.4.17` give `""`; `Owner decision 2026-12-03: placed in v0.4.17\nRuling: keep the cap` gives `Ruling: keep the cap`; `Owner ruling (2026-10-30): keep the cap until v0.5.0` still matches. Mutation removing the skip gives `detection`.
- [ ] 2.2 `TestRecordedDecisionFeedsQueueCheck`: a `status:needs-decision` issue whose newest comment is only a placement note and whose body asks `Owner decision needed: pick A or B` yields no Q3 finding; with an older `Decision:` comment, Q3 names that older line. Generated checks: not needed (one prefix test per line; the examples cover each placement form, emphasis, case, a mixed comment and newest-vs-older ordering).
- [ ] 2.3 Spec delta; `task verify` and `ateam doctor --check` green; evidence recorded here. Gate files changed: none.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
