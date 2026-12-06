# Tasks: init-force-backup-615

## 1. Approval

- [x] 1.1 Owner approves the proposal: judged under hold-my-beer by codex (gpt-6-astra, medium) at sha256:27464da29841, option (a) for D1-D3 (PR #664 ruling comment 7462348846).

## 2. Implementation

- [x] 2.1 D1 (`design.md` D1 (a)): `InitRepo` backs up every non-client-config template file that exists and differs, before writing any file (premise: `internal/bootstrap/bootstrap.go:49-56` limits backups to four paths). Accept: after editing `.agents/contracts/reviewer.md`, `.agents/skills/preflight/SKILL.md`, `openspec/config.yaml` and `AGENTS.md`, `init --force` lists four backups, each holding the edited bytes, and an untouched template file gets none; mutation restoring the four-path filter gives `detection`.
- [x] 2.2 D2 (`design.md` D2 (a)): `ensureGitignore` matches trimmed whole lines and returns a non-`IsNotExist` read error (premise: `bootstrap.go:207-225`). Accept: a `.gitignore` holding `# keep .worktrees/ local` gains `.worktrees/`; a `.gitignore` that is a directory fails init with a read error; mutations back to `strings.Contains` and to discarding the error each give `detection`.
- [x] 2.3 D3 (`design.md` D3 (a)): warning text at `internal/bootstrap/settings.go:41` and `next_steps` at `cmd/ateam/main.go:639`, with the test at `internal/bootstrap/settings_test.go:51` updated; `docs/adoption.md`, `docs/brownfield.md`; spec delta.
- [x] 2.4 `task verify`, `ateam doctor --check` green; evidence recorded here. Gate files: this change will touch none.
  Evidence at `65cd1ae`: `task verify` exit 0; `ateam doctor --check` (`go run ./cmd/ateam`) exit 0, warnings only about this machine (stale MCP processes and hook binary at build 4816b3a, an unranked codex model in the user's config, a shared forge token). Mutations (`task mutate:check`, overlay; `bootstrap.go` SHA-256 `06bec666…` unchanged before and after), each `detection`: backup loop restored to the four-path filter (TestForceInitBacksUpEveryEditedFileItReplaces, "every edited file --force replaces needs a backup"); `present[entry]` back to `strings.Contains` (TestEnsureGitignoreMatchesWholeLines, "only a trimmed whole line counts as present"); read-error check → `if false` (TestEnsureGitignoreReadErrorFailsWithoutWriting, "want a read .gitignore error"). TestForceInitFailedBackupKeepsOriginal now also fails a backup on a contract and on `openspec/config.yaml`. TestForceInitFailureAfterBackupReportsBackups and cmd's TestInitFailureReportsBackups use a read-only `.agents/skills` (skipped as root) instead of a file there, since a file now fails the backup loop's read before any write, which is the intended order. Generated checks: not used; the backup set is one predicate over a fixed template map, covered by four edited paths across contracts, skills, OpenSpec config and a harness document plus untouched templates asserted to get none; the `.gitignore` match is set membership of three fixed entries, covered by a comment containing an entry, a longer path containing one, and a padded exact line.

## 3. Close

- [x] 3.1 After the approving review record (codex (gpt-6-astra, medium) APPROVE at `062e665`; follow-up #671 filed for the symlinked `.gitignore`): apply the spec delta to `openspec/specs/harness/spec.md`, archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
