# Tasks: lease-pid-place-470

## 1. Approval

- [ ] 1.1 Owner approves the proposal and design. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1 (a): the PID branch of `isCallerActiveWriterLease` requires `leaseElsewhere(lease) == ""` around the whole client-PID-or-own-PID expression (premise: `internal/state/state.go:754-756` compares only `lease.PID`; `leaseElsewhere` at `internal/state/writerstatus.go:72-83`). Accept: `TestOwnsWriterLease` (`internal/state/lease_test.go:43`) cases "own PID, other host", "own PID, other pid namespace" and "own PID, no host recorded" are false, for both the client PID and `os.Getpid()`; the own-PID case recording `processPlace()` stays true; mutation dropping the condition shows `detection`.
- [ ] 2.2 Handoff retention, the issue's reproduction (premise: `SaveHandoffReleasingLease` releases through `ownsWriterLease`, `state.go:1501`). Accept: `TestSaveHandoffReleasingLease` (`lease_test.go:93`) gains other-host and other-namespace leases with the caller's PID and no matching terminal, each keeping `writer.json` byte-identical and the cached writer equal to it; test leases that own by PID record `processPlace()`.
- [ ] 2.3 Session-start identity fallback (premise: `ResolveActiveAgentForSession`, `state.go:824`, reached from `internal/hook/hook.go:151`; `ResolveActiveSessionID`, `state.go:1427`). Accept: with no explicit, environment or terminal identity and a non-agent branch, a foreign-place lease carrying the caller's PID resolves agent `agent` and session `""`; the same lease at this place resolves the lease's agent and session; mutation of 2.1 shows `detection` here too.
- [ ] 2.4 Spec delta applied; `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; generated-check decision recorded (examples: the place is three string comparisons already table-tested in `TestClassifyWriterLease`); evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
