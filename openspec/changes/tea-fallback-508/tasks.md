# Tasks: tea-fallback-508

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1: delete `fetchTeaCLICards` and the `tea` branch of `syncGiteaBoard` (premise: `internal/state/forge.go:330-335`, `:593-627`); the no-target error names `GITEA_URL`, a Gitea remote or saved forge settings. Accept: test with a fake `tea` on `PATH` and `ForgeConfig{Provider: ForgeGitea}` asserts the error text and an empty `tea` call log; mutation restoring the fallback gives `detection`.
- [ ] 2.2 Remove or reword the tests and comments that rely on the fallback (premise: `forge_settings_test.go:115`, `reviewrounds_test.go:234`, `queuecheck.go:40-48`, `queuecheck_test.go:314`).
- [ ] 2.3 Doc and instruction lines per proposal item 3 and the spec delta; `AGENTS.md` and `.agents/rules-index.md` rows stay identical; `task verify` and `ateam doctor --check` green; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge on the coordinator's message.
