# Tasks: coordinate-host-625

## 1. Approval

- [ ] 1.1 Owner approves the proposal (D1 host wording, D2 effort default). Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Replace "or `ATEAM_HOST` is unset" in `.agents/skills/coordinate/SKILL.md:18` and `internal/bootstrap/templates.go:416` with the D1 wording (premise: `cmd/ateam/reviewlaunch.go:62-76` detection order, `openspec/specs/harness/spec.md` § Host launch manifest, scenario *Detection order*). Accept: both copies byte-equal after template rendering; `ateam doctor --check` green.
- [ ] 2.2 Apply D2: `docs/adr/0003-roles-and-routes.md:3` status and `:40,42,43` rows; `SKILL.md:18,34`; `.agents/contracts/coordinator.md:11`, `.agents/contracts/judge.md:17`; `internal/bootstrap/templates.go:375,395,416,432`. Accept: `grep` finds no `frontier`/`high` restatement for these three roles outside the architect row and contract; parity green.
- [ ] 2.3 `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; evidence recorded here. Gate files: this change will touch none. Generated checks and mutation: not applicable, no code logic changes (text only; the existing parity test covers template drift).

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
