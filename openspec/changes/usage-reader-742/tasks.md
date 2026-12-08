# Tasks: usage-reader-742

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md` and `design.md`. Hold: OPEN-Q proposal awaits owner approval

## 2. Reader

- [ ] 2.1 `internal/usage`: Antigravity parser and runner with the 60 s cache, 10 s timeout and D4 validation (premise: no usage code, `git log -S remaining_fraction` empty; agy shape in design.md Context). Accept: fixture tests for ok, epoch reset, not found, timeout, non-JSON, fraction 1.2 and −0.1, missing buckets; cache tests with injected clock at 59.999 s and 60 s, and concurrent requests sharing one run.
- [ ] 2.2 `internal/usage`: Codex scan and line parser per D2/D4, behind the shared cache (premise: rollout shape in design.md Context; lines over 64 KiB; judge ruling PR #748 comment 7533145329). Accept: fixture tests for the two-file counterexample, reversed walk order, ties across and within files, null `rate_limits` skipped, secondary null, percent 120 kept, negative/string/missing percent unknown, malformed newest over older valid unknown, unparseable timestamp unknown, 100 KiB line, `CODEX_HOME`.
- [ ] 2.3 `internal/web/server.go`: register `GET /api/usage` beside `/api/shortcuts` (premise `server.go:94-108`, `:186-196`, `:790-803`), outside `s.mu`. Accept: handler test for the four hosts in order, `unknown` carrying no figures, and the loopback/token rule.
- [ ] 2.4 Each new branch mutation-checked with `task mutate:check`; outcomes recorded in the PR.

## 3. Close

- [ ] 3.1 `task verify` and `ateam doctor --check` green; `ateam state debt` lists the walk shortcut.
- [ ] 3.2 After the approving review record, archive this change in a document-only commit and hand off `holding`.
