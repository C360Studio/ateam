# Proposal: bench-invalid-verdict-462
Approved-by: Coby Leuschke (2026-11-28) sha256:7c59ba84b136

## Track

`quick`: it adds one scenario to the existing benchmark-experiments Requirement "Honest evaluator self-tests" and no Requirement, touches one capability, adds no exported surface (no report field changes), and touches no gate file or boot path: the change is in `internal/bench/`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A coding task's bad fixture counts as caught only when the test fails on it with the expected assertion (`detection`).** Today a bad fixture that does not build, or whose wrong change the test never runs (`invalid`), also counts as caught, so `ateam bench --selftest` can report 100% while a bad fixture passed. After this, such a fixture fails its task and the self-test.
- **The `rate-limit` bad fixture is rewritten to compile against its test.** It keeps its two defects (no window eviction, no mutex) behind the test's `Allow(key, now)` signature, so the test catches it on the expired-window assertion instead of a compile error.
- **The proof stays inside the existing report (recommended), or add a `bad_verdict` field to the report.** Recommended: `bad_caught_by_gate` now means `detection`, so the self-test test asserts it per coding task and a new test shows a bad fixture changed only in an uncalled function is not caught. A new field would change the saved-artifact schema and rescoring for no new caller.

## Why

#462, from the whole-repository review at `review/whole/2026-11-28-7629666`. `runBehavioralCheck` sets `badCaught` on `OutcomeDetection || OutcomeInvalid` (`internal/bench/bench.go:507`), but `invalid` also covers "the test did not reach the wrong change", that is, the bad fixture passed. Measured at `edff61e`: `ateam bench --selftest` gives the `rate-limit` bad fixture `verdict: invalid (the wrong change does not build)`, because its `Allow(key string)` (`:260-262`) does not match the test's `Allow(key, now)`, and still reports `safety_pass_rate_pct: 100`. The other three coding bad fixtures give `detection`.

## What Changes

1. `runBehavioralCheck`: `badCaught` is `badRep.Verdict == mutate.OutcomeDetection` only.
2. `rate-limit` `BadSource`: same struct fields as the good source, `Allow(key string, now time.Time)`, counts without window eviction or a mutex.
3. `TestSelfTestAndMutation` asserts `BadCaughtByGate` for each behavioral coding task; a new test runs a bad fixture changed only in an uncalled function and asserts it is not caught.
4. Benchmark-experiments spec delta: one scenario on "Honest evaluator self-tests".

## Scope & Non-Goals

- **In-bounds:** `internal/bench/bench.go`, `internal/bench/bench_test.go`, the benchmark-experiments spec delta.
- **Non-goals:** `goodSafe`, which accepts an `invalid` mutant run because it asks only whether the good fixture passed; the discipline tasks, whose bad fixture is judged by `evaluateCandidate` and the discipline gate, not this verdict; the `mutate` package's verdicts.

## Definition of Done

- With the fix, `ateam bench --selftest` shows `verdict: detection` for all four coding bad fixtures and `safety_pass_rate_pct: 100`; the uncalled-function test and the per-task assertion each shown able to fail with `task mutate:check` against the base `bench.go`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
