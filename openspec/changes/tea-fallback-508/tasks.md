# Tasks: tea-fallback-508

## 1. Approval

- [ ] 1.1 Owner approves the proposal.

## 2. Implementation

- [x] 2.1 D1: delete `fetchTeaCLICards` and the `tea` branch of `syncGiteaBoard` (premise: `internal/state/forge.go:330-335`, `:593-627`); the no-target error names `GITEA_URL`, a Gitea remote or saved forge settings. Accept: test with a fake `tea` on `PATH` and `ForgeConfig{Provider: ForgeGitea}` asserts the error text and an empty `tea` call log; mutation restoring the fallback gives `detection`.
- [x] 2.2 Remove or reword the tests and comments that rely on the fallback (premise: `forge_settings_test.go:115`, `reviewrounds_test.go:234`, `queuecheck.go:40-48`, `queuecheck_test.go:314`).
- [x] 2.3 Doc and instruction lines per proposal item 3 and the spec delta; `AGENTS.md` and `.agents/rules-index.md` rows stay identical; `task verify` and `ateam doctor --check` green; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, then arm auto-merge on the coordinator's message.

## Evidence

- Mutation (2.1): restoring a `tea issues list` call in `syncGiteaBoard`'s no-target branch, `task mutate:check -- -pkg ./internal/state -test TestGiteaWithoutTargetDoesNotCallTea -file internal/state/forge.go -mutant <copy> -expect-text 'want one naming GITEA_URL'`: `detection` (matched `forge_settings_test.go:135: err = <nil>, want one naming GITEA_URL and saved forge settings`).
- Generated checks: not needed; one fixed input (`ForgeConfig{Provider: ForgeGitea}`) and no grammar, law or history.
