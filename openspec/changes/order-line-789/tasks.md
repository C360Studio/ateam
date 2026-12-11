# Tasks: order-line-789

## 1. Approval

- [x] 1.1 Owner approves `proposal.md`. Done: owner "approved per your recommendations" (decisions 1(a), 2(a), 3(a)) at sha256:34a290549fe8, in the developer session.

## 2. Implementation

- [ ] 2.1 Per decision 1, rank `Order:` matches: a line starting with the label (after spaces, `-`/`*`, emphasis) over a prose match; a `>`-quoted line never counts (premise: `orderLineRE` in `internal/state/next.go` matches anywhere and `parseOrder` takes the first). Accept: `> Order: #1 -> #2` above `Order: #2 -> #1` yields `[2 1]`; milestone 39's description as of 2026-12-11 yields `[778 779 784 782 789]`; `Optional work, ahead of v0.4.7. Order: #418 -> #416 -> #287` still yields `[418 416 287]`; mutation restoring first-match gives `detection`.
- [ ] 2.2 Per decision 2, two counted `Order:` lines with different lists make the milestone unordered (`no order:`) and add a `queue-check` finding quoting both; an identical repeat is no conflict. Accept: literal-description tests for conflict and repeat; mutation dropping the conflict check gives `detection`.
- [ ] 2.3 Per decision 3, `afterLineRE` stops accepting a `>` prefix; `queue-check` reports a description whose `After:` lines name different titles. Accept: milestone 34's description as of 2026-12-11 still reads `v0.6.5 Review convergence and model routing` and is reported; a `>`-quoted `After:` above the current one is ignored; mutation gives `detection`.
- [ ] 2.4 Generated-check decision recorded (parser over interacting line forms); `task verify` and `ateam doctor --check` green; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record, archive this change in a document-only commit.
