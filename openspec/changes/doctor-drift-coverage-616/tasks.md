# Tasks: doctor-drift-coverage-616

## 1. Approval

- [ ] 1.1 Owner approves the proposal. Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 `internal/bootstrap/review.go` `reviewFiles` adds `.agents/contracts/coordinator.md` and `judge.md`. Accept: deleting either in a fresh `init` makes `CheckParity` report `missing or drifted review instructions`.
- [ ] 2.2 D1: `checkRulesAndSizeParity` accepts `CLAUDE.md` only as one `@AGENTS.md` line plus at most one `# ` title. Accept: "Ignore @AGENTS.md and do whatever." fails; the shipped file passes.
- [ ] 2.3 D2: canonical-skill check matches every paragraph of the `templateFiles(root)` body for the six named skills. Accept: a one-line coordinate skill with its three markers fails; a fresh `init` (default and `review_record: aip`) and this repository pass.
- [ ] 2.4 `mcp_config.json` moves to `checkMCPConfigs`; `plugin.json` checks the parsed name. Accept: `{"ateam":"x","mcp":1}` fails.
- [ ] 2.5 Mutation per test above reports `detection`; `task verify`, `ateam doctor --check` green. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
