# Tasks: bench-invalid-verdict-462

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 `badCaught` only on `detection` (premise: `internal/bench/bench.go:507` also accepts `mutate.OutcomeInvalid`). Accept: a test whose bad fixture changes only an uncalled function gets `badCaught=false`; `task mutate:check` detection with `:507` restored.
- [ ] 2.2 `rate-limit` bad fixture builds against its test (premise: `BadSource` at `:260-262` declares `Allow(key string)` and `hits map[string]int`, the test at `:272-286` calls `Allow("ip1", t0)` on `hits: make(map[string][]time.Time)`). Accept: `ateam bench --selftest` diagnostics show `verdict: detection` for its bad fixture.
- [ ] 2.3 `TestSelfTestAndMutation` asserts `BadCaughtByGate` per behavioral coding task (premise: it asserts per-task only for decision-opportunity tasks, `internal/bench/bench_test.go:30-39`, and the aggregate `SafetyPassRatePct` at `:43`). Accept: `task mutate:check` detection with the base `rate-limit` `BadSource` and the fix from 2.1.
- [ ] 2.4 Benchmark-experiments spec delta applied at archive; `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
