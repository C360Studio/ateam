# Tasks: remove-bench-565

## 1. Approval

- [x] 1.1 Owner approves the proposal and design: approved 2026-12-06 at sha256:1c758f50a330, recommended options D1-D4 (a), relayed unchanged by the coordinator (t6s).

## 2. Implementation

- [x] 2.1 Delete `internal/bench/`, `benchmarks/`, `cmd/ateam/bench.go`, `cmd/ateam/bench_test.go`; remove the `bench` case and help text (premise: `cmd/ateam/main.go:61-62,84,97`). Move `captureBenchError` (`bench_test.go:144`) to `main_test.go` as `captureStderr` and update callers; drop the `bench --selftest` call and citation in `TestCLISubcommands` (`main_test.go:35,63-64`); replace the `bench` examples in `quoted_commands_test.go:201,303-310,339-343` with another subcommand's flag sets. Accept: `go build ./... && go vet ./...`; `ateam bench` exits 1 with `unknown command "bench"`, asserted in `TestCLISubcommands`.
- [x] 2.2 `Taskfile.yml:85-93,149`: remove `bench:selftest`, `bench:report-check` and the `verify` step (gate file). Accept: `task --list | grep -c bench` prints 0.
- [x] 2.3 Board: remove `/api/benchmarks`, `Benchmarks` field and handler (premise: `internal/web/server.go:23,44,106,726-737`), its entry in `server_test.go:303` and the absence check in `restored_ui_test.go:107-108`; remove `BenchTaskResult`, `SuiteReport`, `benchmarks?` and the `benchmark`/`bench` keywords (`ui/src/lib/board.ts:151-176,220,704`) and the panel (`ui/src/routes/+page.svelte:28,46-47,212-229,1264-1295`). Accept: `task ui:check ui:test ui:build`; the handler and route are deleted, so `GET /api/benchmarks` falls through to the board's SPA fallback like any unknown path (`internal/web/server.go` `/` handler); no new test, the deletion is checked by the build.
- [x] 2.4 `ateam init` stops adding `benchmarks/runs/` (premise: `internal/bootstrap/bootstrap.go:212`); drop the `benchmarks/runs` skip at `internal/testspec/check.go:106`, `.gitignore:5` and in the `test-attribution` Requirement (MODIFIED delta, `openspec/specs/test-attribution/spec.md:69`). Accept: a bootstrap test that `init` into an empty dir writes `.gitignore` without `benchmarks/runs/` and keeps an existing one untouched; mutation re-adding the entry gives `detection`.
- [x] 2.5 Templates and instructions per D3 and Gate 3: `internal/bootstrap/templates.go:177,227-228,268-269,278,321,769`, `reviewrecord.go:21`; `AGENTS.md:7,9,42,60,86,87,101`; `.agents/rules-index.md:11,37,38`; `.agents/protocol.md:7,44,84`; `.agents/README.md:7`; `.agents/skills/preflight/SKILL.md:18`; `internal/hook/hook.go:52-54` comment. Accept: `ateam doctor --check`; `grep -rn 'ateam bench\|experimentation lab' AGENTS.md .agents internal/bootstrap` prints nothing; the `init` test asserts generated files contain no `ateam bench`.
- [x] 2.6 Docs: `README.md:13,15,27,128,165,181-182`, `docs/adoption.md:3,32,81,84,111,374`, `docs/brownfield.md:43`. Accept: `grep -n 'bench' README.md docs/adoption.md docs/brownfield.md` shows only the D4 skip-list entry.
- [ ] 2.7 Evidence: `task verify` and `ateam doctor --check` green on a clean tree; release-note text (design § Migration Plan) in the PR body; the parent of this PR's first deletion commit named as the last commit carrying `claude_events.go`, `codex_events.go`, `gemini_events.go`, `mercury_events.go`, for #565's closing comment.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec deltas (delete both benchmark capabilities from `openspec/specs/`, update `harness` Purpose and replace the positioning Requirement, apply the `test-attribution` delta), archive this change in a document-only commit, then on the coordinator's message merge `main`, ask the owner for the gate approval last, and arm auto-merge when told.
