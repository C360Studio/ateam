# Tasks: lease-pid-place-470

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 PID branch of `isCallerActiveWriterLease` requires `leaseElsewhere(lease) == ""` (premise: `internal/state/state.go:754-756` compares only `lease.PID`). Accept: `TestOwnsWriterLease` cases "no caller session, own PID, other host" and "... other pid namespace" and "... no host recorded" are false; the own-PID case with this place stays true; mutation dropping the condition shows `detection`.
- [ ] 2.2 `TestSaveHandoffReleasingLease` gains "other-host lease with the caller's PID is kept" (writer.json byte-identical), the issue's reproduction. Test leases that own by PID record `processPlace()`.
- [ ] 2.3 Spec delta applied; `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
