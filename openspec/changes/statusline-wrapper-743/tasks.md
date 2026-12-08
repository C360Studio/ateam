# Tasks: statusline-wrapper-743

## 1. Approval

- [ ] 1.1 Owner approves proposal.md and design.md at the digest `ateam state spec-queue` prints. Hold: OPEN-Q proposal awaits owner approval

## 2. Wrapper

- [ ] 2.0 Observe Claude Code's status line invocation on macOS and Linux before any code (premise: the docs say only "runs in a shell"; the spawn call was not found in the 2.1.340 binary, design.md Context). Method: a scratch project's project-scope `statusLine` recording `$0`, `$SHELL`, `ps -o pid,pgid,ppid,args`, cwd and trapped signals across a cancellation; the user's own settings are not touched. Accept: the observed shell, arguments, process group and cancellation signal recorded in design.md; if `run` cannot mirror them, stop and hand off for re-approval.
- [ ] 2.1 `internal/usage`: embedded state and settings splice per D2/D3 (premise: no code writes `statusLine`, `git grep '"statusLine"'` empty; user settings path `internal/bootstrap/bootstrap.go:785-786`; lock pattern `internal/state/state.go:1815-1835`). Accept: byte round-trip on no file, `{}`, no status line, status line with `padding`/`refreshInterval`, CRLF, an escaped literal `"echo \u0061"`, a command with quotes, `$` and a newline, and a symlinked file; install twice equals once; refusals writing nothing on a changed command, a changed or added member, a file changed before rename, non-object and invalid JSON; an unrelated later edit kept; an absent-file install the user added to keeps the file.
- [ ] 2.2 `internal/usage`: cache writer per D4/D6 under `flock` with a 100 ms deadline, temp file and rename (premise: `Window` `internal/usage/usage.go:22-29`, `encodable` `:93`, `WithLock` `internal/state/state.go:1815-1835`). Accept: forced writer interleavings through a read/write seam across separate lock opens equal a test-owned reference join, session entries from different sessions all kept; idle repeat leaves figure and `seen_at` unchanged; held lock skips caching within the deadline; malformed window skipped; `null` `current_usage` kept; entries older than 7 days pruned.
- [ ] 2.3 `cmd/ateam`: `ateam statusline install | uninstall | run` and help (premise: dispatch `cmd/ateam/main.go:66-91`). Accept: D5 tests against the invocation observed in 2.0: an executable path with spaces and an apostrophe; inline shell syntax; stdout and stderr bytes; exit 3; SIGKILL termination reproduced; SIGTERM to `run` removes a shell's sleeping child; a 2 MiB payload byte-equal; unwritable cache and invalid payload change nothing; no `raw` prints nothing and exits 0.
- [ ] 2.4 `internal/usage/usage.go:83`: read `claude` from the cache inside the 60 s cache. Accept: no file, corrupt file, all windows expired → `unknown`; ok with `read_at` the oldest `seen_at`; `/api/usage` handler test.
- [ ] 2.5 `docs/adoption.md`: install, uninstall, project-scope override and moved-binary notes.
- [ ] 2.6 Each new branch mutation-checked with `task mutate:check`; outcomes recorded in the PR.

## 3. Close

- [ ] 3.1 `task verify` and `ateam doctor --check` green.
- [ ] 3.2 After the approving review record, archive this change in a document-only commit.
