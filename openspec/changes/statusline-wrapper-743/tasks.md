# Tasks: statusline-wrapper-743

## 1. Approval

- [ ] 1.1 Owner approves proposal.md and design.md at the digest `ateam state spec-queue` prints. Hold: OPEN-Q proposal awaits owner approval

## 2. Wrapper

- [ ] 2.1 `internal/usage`: settings splice per D2/D3 (premise: no code writes `statusLine`, `git grep '"statusLine"'` empty; user settings path `internal/bootstrap/bootstrap.go:785-786`). Accept: byte round-trip on no status line, `{}`, status line with `padding`/`refreshInterval`, CRLF, a command with quotes and `$`; install twice equals once; refusal on a hand-edited command; non-object and invalid JSON refused with nothing written.
- [ ] 2.2 `internal/usage`: cache writer per D4/D6 with temp file and rename (premise: `Window` `internal/usage/usage.go:22-29`, `encodable` `:93`). Accept: payload-sequence table from the D4 rule (later reset wins; equal reset, higher share wins; idle repeat ignored with `seen_at` unchanged); malformed window skipped; session entries older than 7 days pruned.
- [ ] 2.3 `cmd/ateam`: `ateam statusline install | uninstall | run` and help (premise: dispatch `cmd/ateam/main.go:66-91`). Accept: D5 pass-through tests with a fake command printing stdin and exiting 3, also with an unwritable cache, invalid payload and a 2 MiB payload; no `--wrap` prints nothing and exits 0.
- [ ] 2.4 `internal/usage/usage.go:83`: read `claude` from the cache inside the 60 s cache. Accept: no file, corrupt file, all windows expired → `unknown`; ok with `read_at` the oldest `seen_at`; `/api/usage` handler test.
- [ ] 2.5 `docs/adoption.md`: install, uninstall, project-scope override and moved-binary notes.
- [ ] 2.6 Each new branch mutation-checked with `task mutate:check`; outcomes recorded in the PR.

## 3. Close

- [ ] 3.1 `task verify` and `ateam doctor --check` green.
- [ ] 3.2 After the approving review record, archive this change in a document-only commit.
