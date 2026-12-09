# Tasks: statusline-wrapper-743

## 1. Approval

- [x] 1.1 Owner approved proposal.md and design.md at sha256:99d0ab7180bd on 2026-12-09 in the developer session ("yes, approvedd"), after the judge approved the same digest (PR #753 comment 7552081337).
- [ ] 1.2 Re-approve after the owner's ruling on review R3 ("yes a simple file based system is fine", PR #753 comment 7557408854) changed D4, D5, D6, the proposal and the spec delta. Hold: OPEN-Q proposal awaits owner approval

## 2. Wrapper

- [x] 2.0 Observe Claude Code's status line invocation before any code. macOS observed 2026-12-08 and recorded in design.md § Task 2.0 (`/bin/sh -c`, new process group, SIGTERM to the group). Linux not observed and cut by the owner's Q2 ruling ("#743: settings (a), Linux (b).", PR #753 comment 7552008362; #756): install refuses outside macOS.
- [x] 2.1 `internal/usage`: embedded state and settings splice per D2/D3 (premise: no code writes `statusLine`, `git grep '"statusLine"'` empty; user settings path `internal/bootstrap/bootstrap.go:785-786`; lock pattern `internal/state/state.go:1815-1835`). Accept: byte round-trip on no file, `{}`, no status line, status line with `padding`/`refreshInterval`, CRLF, an escaped literal `"echo \u0061"`, a command with quotes, `$` and a newline, and a symlinked file; install twice equals once; refusals writing nothing on a changed command, a changed or added member, a file changed before the final re-read (test seam), the Q1 (a) limit stated in help, non-object and invalid JSON; an unrelated later edit kept; an absent-file install the user added to keeps the file.
- [ ] 2.2 `internal/usage`: replace the locked cache with D4's append-only log (premise: `Window` `internal/usage/usage.go:22-29`, `encodable` `:93`; the R2 validation in `internal/usage/claude.go`). Accept: concurrent appends from separate processes and every line order equal a test-owned reference join; session snapshots from different sessions all kept; idle repeat leaves figure and `seen_at` unchanged; torn, non-object, bad-`seen_at` and bad-window lines skipped, never 0; files older than 8 days deleted; `null` `current_usage` kept; every line carries `"host": "claude"`; no lock or temporary file remains in the code.
- [x] 2.3 `cmd/ateam`: `ateam statusline install | uninstall | run` and help (premise: dispatch `cmd/ateam/main.go:66-91`). Accept: D5 tests against the invocation observed in 2.0: an executable path with spaces and an apostrophe; inline shell syntax; stdout and stderr bytes; exit 3; SIGKILL termination reproduced; SIGTERM to `run` removes a shell's sleeping child; a 2 MiB payload byte-equal; unwritable log and invalid payload change nothing; no `raw` prints nothing and exits 0; `install` on a non-darwin GOOS (test seam) exits 1 naming #756 and writes nothing.
- [ ] 2.4 `internal/usage/usage.go:83`: read `claude` from the log inside the 60 s cache. Accept: no file, unreadable file, all windows expired → `unknown`; ok with `read_at` the oldest `seen_at`; `/api/usage` handler test, including a log with invalid lines.
- [ ] 2.5 `docs/adoption.md`: install, uninstall, project-scope override and moved-binary notes; the log's location, 8-day retention and the 20 ms drop.
- [ ] 2.6 Each new branch mutation-checked with `task mutate:check`; outcomes recorded in the PR. Done: 32 `detection`s (31 by `ateam mutate`, the signal re-raise by a hand-built mutant binary since it runs out of process); first-round survivors closed by new test cases, and two redundant canonical-form guards removed because the full command comparison already covers them. To redo for the D4/D5 rewrite.

- [ ] 2.7 Review R3 per D5: saving runs while the command runs and delays completion by at most 20 ms. Accept, with the append blocked through a seam: a command that exits at once without reading stdin, a command that reads stdin, and no `raw` each exit within the bound with output and status unchanged, and the reading is dropped (fails first against `61d8ece`'s `<-cached` wait); with the append unblocked, a payload whose stdin stays open after its closing brace is logged before the command exits; no second process is started; mutation-checked.

## 3. Close

- [ ] 3.1 `task verify` and `ateam doctor --check` green.
- [ ] 3.2 After the approving review record, archive this change in a document-only commit.
