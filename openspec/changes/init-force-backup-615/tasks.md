# Tasks: init-force-backup-615

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1 (`design.md` D1 (a)): `InitRepo` backs up every non-client-config template file that exists and differs, before writing any file (premise: `internal/bootstrap/bootstrap.go:49-56` limits backups to four paths). Accept: after editing `.agents/contracts/reviewer.md`, `.agents/skills/preflight/SKILL.md`, `openspec/config.yaml` and `AGENTS.md`, `init --force` lists four backups, each holding the edited bytes, and an untouched template file gets none; mutation restoring the four-path filter gives `detection`.
- [ ] 2.2 D2 (`design.md` D2 (a)): `ensureGitignore` matches trimmed whole lines and returns a non-`IsNotExist` read error (premise: `bootstrap.go:207-225`). Accept: a `.gitignore` holding `# keep .worktrees/ local` gains `.worktrees/`; a `.gitignore` that is a directory fails init with a read error; mutations back to `strings.Contains` and to discarding the error each give `detection`.
- [ ] 2.3 D3 (`design.md` D3 (a)): warning text at `internal/bootstrap/settings.go:41` and `next_steps` at `cmd/ateam/main.go:639`, with the test at `internal/bootstrap/settings_test.go:51` updated; `docs/adoption.md`, `docs/brownfield.md`; spec delta.
- [ ] 2.4 `task verify`, `ateam doctor --check` green; evidence recorded here. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
