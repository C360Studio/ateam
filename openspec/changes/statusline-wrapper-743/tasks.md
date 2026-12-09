# Tasks: statusline-wrapper-743

## 1. Approval

- [x] 1.1 Owner approved proposal.md and design.md at sha256:99d0ab7180bd on 2026-12-09 in the developer session ("yes, approvedd"), after the judge approved the same digest (PR #753 comment 7552081337).
- [ ] 1.2 Re-approve after the owner's R3 ruling ("#743 R3: (a)", PR #753 comment 7556692531) changed D5, the proposal and the spec delta. Hold: OPEN-Q proposal awaits owner approval

## 2. Wrapper

- [x] 2.0 Observe Claude Code's status line invocation before any code. macOS observed 2026-12-08 and recorded in design.md § Task 2.0 (`/bin/sh -c`, new process group, SIGTERM to the group). Linux not observed and cut by the owner's Q2 ruling ("#743: settings (a), Linux (b).", PR #753 comment 7552008362; #756): install refuses outside macOS.
- [x] 2.1 `internal/usage`: embedded state and settings splice per D2/D3 (premise: no code writes `statusLine`, `git grep '"statusLine"'` empty; user settings path `internal/bootstrap/bootstrap.go:785-786`; lock pattern `internal/state/state.go:1815-1835`). Accept: byte round-trip on no file, `{}`, no status line, status line with `padding`/`refreshInterval`, CRLF, an escaped literal `"echo \u0061"`, a command with quotes, `$` and a newline, and a symlinked file; install twice equals once; refusals writing nothing on a changed command, a changed or added member, a file changed before the final re-read (test seam), the Q1 (a) limit stated in help, non-object and invalid JSON; an unrelated later edit kept; an absent-file install the user added to keeps the file.
- [x] 2.2 `internal/usage`: cache writer per D4/D6 under `flock` with a 100 ms deadline, temp file and rename (premise: `Window` `internal/usage/usage.go:22-29`, `encodable` `:93`, `WithLock` `internal/state/state.go:1815-1835`). Accept: forced writer interleavings through a read/write seam across separate lock opens equal a test-owned reference join, session entries from different sessions all kept; idle repeat leaves figure and `seen_at` unchanged; held lock skips caching within the deadline; malformed window skipped; `null` `current_usage` kept; entries older than 7 days pruned.
- [x] 2.3 `cmd/ateam`: `ateam statusline install | uninstall | run` and help (premise: dispatch `cmd/ateam/main.go:66-91`). Accept: D5 tests against the invocation observed in 2.0: an executable path with spaces and an apostrophe; inline shell syntax; stdout and stderr bytes; exit 3; SIGKILL termination reproduced; SIGTERM to `run` removes a shell's sleeping child; a 2 MiB payload byte-equal; unwritable cache and invalid payload change nothing; no `raw` prints nothing and exits 0; `install` on a non-darwin GOOS (test seam) exits 1 naming #756 and writes nothing.
- [x] 2.4 `internal/usage/usage.go:83`: read `claude` from the cache inside the 60 s cache. Accept: no file, corrupt file, all windows expired → `unknown`; ok with `read_at` the oldest `seen_at`; `/api/usage` handler test.
- [x] 2.5 `docs/adoption.md`: install, uninstall, project-scope override and moved-binary notes.
- [x] 2.6 Each new branch mutation-checked with `task mutate:check`; outcomes recorded in the PR. Done: 32 `detection`s (31 by `ateam mutate`, the signal re-raise by a hand-built mutant binary since it runs out of process); first-round survivors closed by new test cases, and two redundant canonical-form guards removed because the full command comparison already covers them.

- [ ] 2.7 Review R3 per D5: every host-facing `run` hands the complete payload to the internal saver (`run` without `--state`) and never waits for its caching or exit. Accept, each with the save blocked through a seam and the wrapper's exit status, output and exit observed before the save is released, then the save landing afterwards (fails first against `a8d8fbf`'s `<-cached` wait): a command that reads stdin; a command that exits at once without reading stdin, with a complete valid payload larger than a pipe buffers; a host-facing invocation with no `raw`. The saver holds neither output pipe, starts no saver, and is reached by a group SIGTERM; mutation-checked.

## 3. Close

- [ ] 3.1 `task verify` and `ateam doctor --check` green.
- [ ] 3.2 After the approving review record, archive this change in a document-only commit.
