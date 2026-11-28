# Tasks: bench-invalid-verdict-462

## 1. Approval

- [x] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 `badCaught` only on `detection` (premise: `internal/bench/bench.go:507` also accepts `mutate.OutcomeInvalid`). Accept: a test whose bad fixture changes only an uncalled function gets `badCaught=false`; `task mutate:check` detection with `:507` restored.
- [x] 2.2 `rate-limit` bad fixture builds against its test (premise: `BadSource` at `:260-262` declares `Allow(key string)` and `hits map[string]int`, the test at `:272-286` calls `Allow("ip1", t0)` on `hits: make(map[string][]time.Time)`). Accept: `ateam bench --selftest` diagnostics show `verdict: detection` for its bad fixture.
- [x] 2.3 `TestSelfTestAndMutation` asserts `BadCaughtByGate` per behavioral coding task (premise: it asserts per-task only for decision-opportunity tasks, `internal/bench/bench_test.go:30-39`, and the aggregate `SafetyPassRatePct` at `:43`). Accept: `task mutate:check` detection with the base `rate-limit` `BadSource` and the fix from 2.1.
- [ ] 2.4 Benchmark-experiments spec delta applied at archive; `task verify`, `ateam doctor --check`, `ateam bench --selftest`.
- [x] 2.5 Rewrite the synthetic report inputs' `evaluator_sha256` and run `sha256` and re-export their outputs (premise: `evaluatorDigest` hashes the grader sources, `internal/bench/experiment.go:292-308`, so the `bench.go` edit fails `TestReportWorkedExamples` and `TestBenchExportAndCheckCLI` with `evaluator mismatch`; procedure in `internal/bench/testdata/report/README.md`). Accept: the re-exported outputs differ only in the evaluator digest and dependent evidence digests; both tests pass.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge when the coordinator says so.
