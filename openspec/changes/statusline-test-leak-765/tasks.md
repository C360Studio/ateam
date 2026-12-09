# Tasks: statusline-test-leak-765

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Per decision 1, resolve the log directory in `RunStatusLine` before `go logPayload` (premise: `internal/usage/claude.go` `appendLine` calls `cacheDir()` at write time). Accept: with the append blocked by `beforeAppend`, `HOME` and `XDG_CACHE_HOME` moved to a second directory before release, the line lands under the first directory's literal path and nothing under the second; mutation moving the lookup back into the goroutine gives `detection`.
- [ ] 2.2 Per decision 2, count appends in flight and have `isolateHome` fail a test whose append is still pending after 3 s. Accept: the settle helper reports pending while the append is blocked and settled after release; mutation dropping the count gives `detection`.
- [ ] 2.3 Generated-check decision recorded; `task verify` and `ateam doctor --check` green; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record, archive this change in a document-only commit.
