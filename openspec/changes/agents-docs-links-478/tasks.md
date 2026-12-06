# Tasks: agents-docs-links-478

## 1. Approval

- [ ] 1.1 Owner approves the proposal (D1, D2) at the digest `task spec:queue` prints. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1: `.agents/README.md` contracts paragraph links coordinator and judge; `templates.go` `defaultAgentsReadmeMD` line names all five contracts. Accept: every file under `.agents/contracts/` is linked from `.agents/README.md`.
- [ ] 2.2 D2: `.agents/README.md` *What `ateam doctor` Checks* gains the fail and warn items, checked against `runDoctor` in `cmd/ateam/main.go`.
- [ ] 2.3 `__pycache__` backticked in `.agents/README.md:7`, `.agents/protocol.md:7`, `templates.go` `defaultAgentsMD` and `defaultProtocolMD`.
- [ ] 2.4 `.agents/protocol.md` one blank line before *Test-to-spec attribution* and before § 4; `AGENTS.md:7` names Antigravity (`agy`).
- [ ] 2.5 `internal/bootstrap/wording_test.go` pins the shipped text of 2.1 and 2.3. Accept: `task mutate:check` restoring the unquoted `__pycache__` in `defaultProtocolMD` reports `detection`.
- [ ] 2.6 `task verify`, `ateam doctor --check` green. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
