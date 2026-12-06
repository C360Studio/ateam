# Tasks: lease-pid-place-470

## 1. Approval

- [x] 1.1 Owner approves the proposal and design: judged under hold-my-beer by codex (gpt-6-astra, medium), judge-470-1796559510 at sha256:21fff5698d59, re-approved by judge-470-1796563789 at sha256:83efb939e06b; D1(a), D2(a).

## 2. Implementation

- [x] 2.1 D1 (a): the PID branch of `isCallerActiveWriterLease` requires `leaseElsewhere(lease) == ""` around the whole client-PID-or-own-PID expression (premise: `internal/state/state.go:754-756` compares only `lease.PID`; `leaseElsewhere` at `internal/state/writerstatus.go:72-83`). Accept: `TestOwnsWriterLease` (`internal/state/lease_test.go:43`) cases "own PID, other host", "own PID, other pid namespace" and "own PID, no host recorded" are false, for both the client PID and `os.Getpid()`; the own-PID case recording `processPlace()` stays true; mutation dropping the condition shows `detection`.
- [x] 2.2 Handoff retention, the issue's reproduction (premise: `SaveHandoffReleasingLease` releases through `ownsWriterLease`, `state.go:1501`). Accept: `TestSaveHandoffReleasingLease` (`lease_test.go:93`) gains other-host and other-namespace leases with the caller's PID and no matching terminal, each keeping `writer.json` byte-identical and the cached writer equal to it; test leases that own by PID record `processPlace()`.
- [x] 2.3 Session-start identity fallback (premise: `ResolveActiveAgentForSession`, `state.go:824`, reached from `internal/hook/hook.go:151`; `ResolveActiveSessionID`, `state.go:1427`). Accept: with no explicit, environment or terminal identity and a non-agent branch, a foreign-place lease carrying the caller's PID resolves agent `agent` and session `""`; the same lease at this place resolves the lease's agent and session; mutation of 2.1 shows `detection` here too.
- [x] 2.4 Spec delta applied; `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; generated-check decision recorded (examples: the place is three string comparisons already table-tested in `TestClassifyWriterLease`); evidence recorded here.
  Evidence at `b683a3d`: `task verify` exit 0; `ateam doctor --check` exit 0; `ateam bench --selftest` exit 0. Mutation (`ateam mutate`, overlay; mutant drops `leaseElsewhere(lease) == "" &&` from `internal/state/state.go:756`): `TestOwnsWriterLease`, `TestSaveHandoffReleasingLease` and `TestForeignPlacePIDGivesNoIdentity` each → `detection`. Generated checks: not used; the place is the existing three-way comparison already table-tested in `TestClassifyWriterLease` (`internal/state/writerstatus_test.go:12`), and the examples cross each of its outcomes (this place, other host, other namespace, no host) with both PID sources (client PID, own PID) on the ownership table, plus release and identity paths. The spec delta is applied to `openspec/specs/harness/spec.md` at archive (task 3.1).

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
