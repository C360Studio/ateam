# Design: remove-bench-565

Drafted by claude (opus, medium), following the read-only design skill, from #565 and its 2026-12-02 scope comment. Line numbers are at `4816b3a`.

## Context

- `internal/bench/` (82 Go files incl. tests, plus `testdata/`) and `benchmarks/` (docs, experiment configs and results). Only importers: `cmd/ateam/bench.go:12` and `internal/web/server.go:23`. `internal/bench` imports `internal/mutate`, not the reverse.
- `cmd/ateam/main.go:61-62` dispatches `bench`; `:84` usage title "Benchmark & PM Board"; `:97` help line; unknown commands already exit 1 at `:76-79`.
- `cmd/ateam/bench_test.go:144` defines `captureBenchError`, used by ~40 tests in `commitstatus_test.go`, `lease_handoff_test.go`, `main_test.go`, `read_handoff_test.go`, `reviewlaunch_test.go`, `state_writer_test.go`, `strayhold_test.go`. `main_test.go:35` cites *Honest evaluator self-tests*; `:63-64` runs `bench --selftest`. `quoted_commands_test.go:201,303-310,339-343` use `bench` flag sets as examples.
- `Taskfile.yml:85-93` `bench:selftest`, `bench:report-check`; `:149` the `verify` step. Gate file since #607 (`scripts/gate-files.sh`).
- `internal/web/server.go:44` `Benchmarks *bench.SuiteReport` in the dashboard payload; `:106` route; `:726-737` handler. `server_test.go:303` lists `/api/benchmarks` among auth-checked reads; `restored_ui_test.go:107-108` asserts the field is absent.
- `ui/src/lib/board.ts:151-176` `BenchTaskResult`, `SuiteReport`; `:220` `benchmarks?`; `:704` keyword cluster. `ui/src/routes/+page.svelte:28,46-47,212-229,1264-1295` panel.
- Instructions: `AGENTS.md:7,9` identity, `:42` command, `:60` mutation row Where names `internal/bench`, `:86` self-test row, `:87` verify row ("benchmark self-test"), `:101` Merge gate. `.agents/rules-index.md:11,37,38`. `.agents/protocol.md:7` ("experimentation lab", "Benchmark self-tests…"), `:44` Gate 3, `:84` `benchmarks/runs` skip. `.agents/README.md:7`. `.agents/skills/preflight/SKILL.md:18`.
- Templates adopters receive: `internal/bootstrap/templates.go:177,278` adoption scope, `:227-228` and `:268-269` rule rows, `:321` skip list, `:769` `protocolVerifyStep`; `reviewrecord.go:21` `protocolVerifyStepAIP` (swapped at `:93`, so both strings change together). `bootstrap.go:212` appends `benchmarks/runs/`.
- Docs: `README.md:13,15,27,128,165,181-182`; `docs/adoption.md:3,32,81,84,111,374`; `docs/brownfield.md:43`.
- Kept references: `internal/testspec/check.go:106` and `.gitignore:5` skip `benchmarks/runs` (removed: no producer remains); `internal/state/shortcut.go:45` skips `benchmarks` dirs (D4); `internal/hook/hook.go:52-54` comment names "the bench fixtures" as in-process readers (reworded); `internal/state/state.go:1892` and `prop_fuzz_test.go:229` seed card text (unchanged); `docs/adr/0002…:128` (history, unchanged).
- Spec: `openspec/specs/benchmark-experiments/spec.md` (26 Requirements), `benchmark-reports/spec.md` (4); `harness/spec.md:5` Purpose, `:406-424` *Accurate lab positioning and adoption boundaries*.
- `.github/` and `.gitea/` workflows: `grep -rn bench` finds nothing; CI calls `task verify`.

## Goals / Non-Goals

**Goals:** no `ateam bench`, `internal/bench`, `/api/benchmarks` or benchmark Definition of Done text in this repository or in what `ateam init` writes; identity text without the lab claim.

**Non-goals:** see proposal. Token accounting comes back from history under #273/#326/#327.

## Decisions

**D1. How `ateam bench` goes.**
- **(a) Recommended: delete outright.** `ateam bench` hits the existing unknown-command path (exit 1, usage). Cost: none beyond the deletion. Blast radius: an adopter that upgrades the binary before regenerating instructions sees its `task verify` fail on the `bench:selftest` step, loudly, naming the command. Forecloses nothing; history keeps the code.
- **(b) Stub that fails with a pointer** to the release notes, for one release. ~6 lines and a test, then a follow-up to delete it. Friendlier message, same failure.
- **(c) Stub that exits 0.** Hides the stale step, so adopters keep a dead gate indefinitely. Not recommended.
- *Adopter seam:* remove any Taskfile step calling `ateam bench --selftest`, then rerun `ateam init --force` (or edit by hand) to drop the generated rule row and Definition of Done text. Doing nothing: `task verify` fails at that step after upgrade.

**D2. Which spec capabilities go.**
- **(a) Recommended: both** `benchmark-experiments` and `benchmark-reports`, as REMOVED deltas (each with Reason/Migration), deleted from `openspec/specs/` at archive. `benchmark-reports` governs only `ateam bench export`.
- **(b) Only `benchmark-experiments`** (the issue's literal list). Leaves four Requirements no code or test cites.
- *Adopter seam:* none; specs are this repository's.

**D3. Identity wording.**
- **(a) Recommended: "an opinionated, Go-first harness"** in `AGENTS.md`, README, adoption guide, protocol, `.agents/README.md` and the templates; the second `AGENTS.md` paragraph becomes "What works is judged by use across the repositories that adopt it; ateam measures nothing itself. See adoption boundaries…". `harness` Requirement replaced (REMOVED and ADDED, since a MODIFIED block cannot drop a scenario) by *Accurate positioning and adoption boundaries*; its benchmark scenario becomes *Interpreting discipline claims* plus *No benchmark gate in generated instructions*.
- **(b) Keep "lab"**, drop only "experimentation" and the measuring sentence. Smaller diff, but the word still claims the role the owner retired.
- *Adopter seam:* their generated `.agents/protocol.md` and `.agents/README.md` change wording on the next `ateam init --force`; no behaviour.

**D4. The shortcut scanner's `benchmarks` skip** (`internal/state/shortcut.go:45`, listed at `docs/adoption.md:28`).
- **(a) Recommended: keep it.** No adopter-visible change. Cost: one stale-looking map entry.
- **(b) Drop it.** An adopter's own `benchmarks/` folder starts being scanned and may report new shortcuts on upgrade.

**Gate 3 text.** Protocol Gate 3 becomes `task mutate:check` & `task merge:check`; the Definition of Done keeps four gates. Not a choice: the self-test was one item of Gate 3.

## Risks / Trade-offs

- Sequencing: other in-flight PRs touching `templates.go`, `AGENTS.md` or `Taskfile.yml` will conflict; merge `main` (never rebase) before the gate approval.
- The rule row count check (`internal/bootstrap`) must drop by one in `AGENTS.md`, `rules-index.md` and both templates together, or `doctor` fails; the existing parity tests catch a mismatch.
- `captureBenchError` is renamed `captureStderr` and moved to `main_test.go`; a pure rename across seven files.

## Migration Plan

Release-note text (PR body, for the release that carries this): `ateam bench`, `internal/bench`, `/api/benchmarks` and `benchmarks/` are gone. Adopters remove any Taskfile step calling `ateam bench --selftest` and regenerate or edit the generated `AGENTS.md`, `.agents/rules-index.md` (one row fewer in each; the row counts must still match) and `.agents/protocol.md`. `ateam init` no longer adds `benchmarks/runs/` to `.gitignore`; an existing line can stay. Rollback: revert the squash commit.

## Open Questions

None open; D1-D4 carry recommended options for the owner's approval.
