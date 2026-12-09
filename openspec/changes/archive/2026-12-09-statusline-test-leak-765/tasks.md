# Tasks: statusline-test-leak-765

## 1. Approval

- [x] 1.1 Owner approves the proposal: judged under hold-my-beer by codex (gpt-6-astra, medium), run judge-765-1796848544, at sha256:8a07441271a8, decisions 1(a) and 2(a) (PR #768 ruling comment 7565029796).

## 2. Implementation

- [x] 2.1 Per decision 1, resolve the log directory in `RunStatusLine` before `go logPayload` (premise: `internal/usage/claude.go` `appendLine` calls `cacheDir()` at write time). Accept: with the append blocked by `beforeAppend`, `HOME` and `XDG_CACHE_HOME` moved to a second directory before release, the line lands under the first directory's literal path and nothing under the second; mutation moving the lookup back into the goroutine gives `detection`.
- [x] 2.2 Per decision 2, count appends in flight and have `isolateHome` fail a test whose append is still pending after 3 s. Accept: the settle helper reports pending while the append is blocked and settled after release; mutation dropping the count gives `detection`.
- [x] 2.3 Generated-check decision recorded; `task verify` and `ateam doctor --check` green; evidence recorded here.
  Evidence (implementation commit): `TestRunAppendsWhereItStarted` blocks the append through `beforeAppend`, moves `HOME` and `XDG_CACHE_HOME` to a second directory, releases, and expects the line at the literal `<first>/Library/Caches/ateam/claude-statusline-2026-12-09.jsonl` (darwin) or `<first>/.cache/ateam/…` (other platforms) and no file under the second; it also expects `appendsSettled` false while blocked and true after release. `isolateHome` registers its 3 s settle check after its `Setenv` calls, so it runs before the environment is restored and the directory removed. `task mutate:check` on `internal/usage/claude.go`: resolving the directory inside `appendLine` at write time (the pre-#765 behaviour) → `detection` ("append wrote under the later HOME"); dropping `appending.Add`/`Done` → `detection` ("a blocked append counted as settled"). A first mutant calling `cacheDir()` as the goroutine's argument was `invalid` (unused `dir`), then a `survivor` once `dir` was kept: that call still runs before the environment changes, so it is not the bug. File SHA-256 unchanged after each run. Generated checks: not used; the one ordering that matters (environment changed between run's start and the append) is forced deterministically by the seam, and the other orderings are the existing `RunStatusLine` tests. `RunStatusLine` has one production caller (`cmd/ateam/statusline.go:51`, a separate process). Not covered: Windows.

## 3. Close

- [x] 3.1 After the approving review record (codex (gpt-6-astra, medium), APPROVE at f0f15a2, PR #768 comment 7565362076), archive this change in a document-only commit.
