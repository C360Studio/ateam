# Tasks: coordinate-host-625

## 1. Approval

- [x] 1.1 Owner approves the proposal (D1 host wording, D2 effort default): judged under hold-my-beer by codex (gpt-6-astra, medium) at sha256:0027b0453ae8, D1 and D2 as written, quick track confirmed (https://github.com/C360Studio/ateam/pull/660#issuecomment-7460707921).

## 2. Implementation

- [x] 2.1 Replace "or `ATEAM_HOST` is unset" in `.agents/skills/coordinate/SKILL.md:18` and `internal/bootstrap/templates.go:416` with the D1 wording (premise: `cmd/ateam/reviewlaunch.go:62-76` detection order, `openspec/specs/harness/spec.md` § Host launch manifest, scenario *Detection order*). Accept: both copies byte-equal after template rendering; `ateam doctor --check` green.
- [x] 2.2 Apply D2: `docs/adr/0003-roles-and-routes.md:3` status and `:40,42,43` rows; `SKILL.md:18,34`; `.agents/contracts/coordinator.md:11`, `.agents/contracts/judge.md:17`; `internal/bootstrap/templates.go:375,395,416,432`. Accept: `grep` finds no `frontier`/`high` restatement for these three roles outside the architect row and contract; parity green.
- [x] 2.3 `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; evidence recorded here. Gate files: this change will touch none. Generated checks and mutation: not applicable, no code logic changes (text only; the existing parity test covers template drift).
  Evidence at `13a8b17`: `task verify` exit 0 (after `npm ci` in `ui/`); `ateam doctor --check` exit 0 (warnings are machine-local: stale MCP/hook builds, shared forge token); `go test ./internal/bootstrap/ ./cmd/ateam/` ok. `ateam bench --selftest` is unavailable: the benchmark suite was removed by #646 (`d60bdda`), so there is no such command or task. `grep` for `frontier`…`high` across `.agents`, `docs`, `internal/bootstrap`, `cmd` leaves only the architect row/contract and ADR 0002's general rank text.

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
