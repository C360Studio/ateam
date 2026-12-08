# Tasks: usage-reader-742

## 1. Approval

- [x] 1.1 Approved by the hold-my-beer judge, codex (gpt-6-astra, medium), at sha256:90f14931b227 (2026-12-08), recommended options (PR #748 comment 7533257069).

## 2. Reader

- [x] 2.1 `internal/usage`: Antigravity parser and runner with the 60 s cache, 10 s timeout and D4 validation (premise: no usage code, `git log -S remaining_fraction` empty; agy shape in design.md Context). Accept: fixture tests for ok, epoch reset, not found, timeout, non-JSON, fraction 1.2 and −0.1, missing buckets; cache tests with injected clock at 59.999 s and 60 s, and concurrent requests sharing one run.
- [x] 2.2 `internal/usage`: Codex scan and line parser per D2/D4, behind the shared cache (premise: rollout shape in design.md Context; lines over 64 KiB; judge ruling PR #748 comment 7533145329). Accept: fixture tests for the two-file counterexample, reversed walk order, ties across and within files, null `rate_limits` skipped, secondary null, percent 120 kept, negative/string/missing percent unknown, malformed newest over older valid unknown, unparseable timestamp unknown, 100 KiB line, `CODEX_HOME`.
- [x] 2.3 `internal/web/server.go`: register `GET /api/usage` beside `/api/shortcuts` (premise `server.go:94-108`, `:186-196`, `:790-803`), outside `s.mu`. Accept: handler test for the four hosts in order, `unknown` carrying no figures, and the loopback/token rule.
- [x] 2.4 Each new branch mutation-checked with `task mutate:check`; outcomes recorded in the PR. Done: 24 mutants, 24 `detection`s (PR #748 description).

## 3. Review round 1

- [x] 3.0 R1 (REQUEST CHANGES at b21010b, PR #748 comment 7534244086): every parsed source time (Codex event timestamp, Codex `resets_at`, Antigravity `reset_time`) must encode with `time.Time.MarshalJSON`, else that host is `unknown` and the others are returned (premise `internal/usage/codex.go:174-178,220-222`, `antigravity.go:87-89`). Accept: tests for year-10000 resets, +24:00 zones with +23:59 and 9999-12-31T23:59:59Z controls, whole-report encoding and the HTTP body; six mutants detected.

## 4. Close

- [x] 4.1 `task verify` and `ateam doctor --check` green.
- [x] 4.2 After the approving review record, archive this change in a document-only commit. Archived after the approving record (codex (gpt-6-astra, medium), APPROVE at fbb5822, PR #748 comment 7534478753); auto-merge armed on the coordinator's message.
