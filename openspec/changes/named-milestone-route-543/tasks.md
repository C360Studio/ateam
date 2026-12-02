# Tasks: named-milestone-route-543

## 1. Approval

- [ ] 1.1 Owner (or a judge under hold-my-beer) approves the proposal and design.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1 `internal/state/next.go:113-210`: `computeNext` takes a milestone title; when set, it matches it case-insensitively against cached titles, skips `earliestMilestone` (`:214`), and returns `milestone has no order` or `no open issue in milestone`; `ComputeNext` keeps the default. Accept: `TestComputeNextReasons` rows for a scoped ordered milestone while the global order is ambiguous (names its first startable issue), a scoped milestone without `Order:`, an unknown title, and a scoped walk with all skipped; `task mutate:check` `detection` with the scope ignored and with the no-order reason removed.
- [ ] 2.2 D2 `cmd/ateam/main.go:155-156,512-528,178-185`: pass `args[1:]`, parse `--milestone`, exit 2 on a parse error or positional argument, 0 on `-h`; usage line names the flag. Accept: a CLI test that `state next --bogus` and `state next extra` exit 2 before any sync; `TestCheckQuotedCommand` (`cmd/ateam/quoted_commands_test.go:331`) gains a passing `ateam state next --milestone <title>` row.
- [ ] 2.3 D3 `.agents/skills/coordinate/SKILL.md:14` and `internal/bootstrap/templates.go:409`. Accept: a new shipped-text test function in `internal/bootstrap/coordinator_test.go`; `ateam doctor --check` parity.
- [ ] 2.4 D4, D5 `.agents/contracts/judge.md:3,7` and `templates.go:380,384`. Accept: the same test function asserts both sentences.
- [ ] 2.5 D6 spec delta (two ADDED Requirements in `specs/harness/spec.md`); `task spec:check`, `task test:spec`.
- [ ] 2.6 File the split issues from proposal § Scope (comments 2, 4, 5) and link them on #543.
- [ ] 2.7 `task verify`, `ateam doctor --check`, `ateam bench --selftest`; quote `scripts/gate-files.sh <pr>` output in the handoff.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
