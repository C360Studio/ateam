# Tasks: order-emphasis-610

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Shared label leniency (premise: `internal/state/next.go:50` `orderLineRE` has no `[*_]*` after `order:`, while `afterLineRE` and `dependsLineRE` at `:52-53` do). Accept: `**Order:** #1 -> #2` and `_Order:_ #1 -> #2` parse as `[1 2]`; `**After:** A` and `**Depends on:** #3` still parse.
- [ ] 2.2 Refuse a lossy `Order:` line (D2). Accept: `Order: #1 > #2` and `Order: #1, #2 and #3` parse as no order; `Order: [#1](url) -> #2` stays no order; a line ending in prose without `#n` still parses.
- [ ] 2.3 Stop `next` on an `After:`-named milestone with open issues and no order (D3; premise: `earliestMilestone` at `internal/state/next.go:247` considers only ordered milestones). Accept: A with open issues and `**Order:**` refused-or-absent, B `After: A` → `None: milestone has no order`, `Milestone: A`, no number.
- [ ] 2.4 Spec delta scenarios in `openspec/changes/order-emphasis-610/specs/harness/spec.md`; table test in `internal/state/next_test.go` with literal slices and `// spec:` citations; mutation removing `[*_]*` shown as `detection`; `task verify`, `ateam doctor --check`, `ateam bench --selftest`. Touches no gate file.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
