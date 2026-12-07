# Tasks: init-gitignore-symlink-671

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 `ensureGitignore` checks `.gitignore` with `os.Lstat` first; a link (live or dangling) that lacks an entry yields a warning naming the link and the missing lines and writes nothing (premise: `bootstrap.go:198-225` reads then `os.WriteFile`s through the link; `os.ReadFile` on a dangling link returns not-exist, so today init creates the target). Accept: a link whose target lacks `.worktrees/` leaves the target's bytes and the link unchanged; a dangling link leaves no target file; a regular file still gains the entries; a link with every entry yields no warning.
- [ ] 2.2 `InitResult` gains `Warnings`; `ateam init` prints each on stderr as `ateam init: warning: <text>` and exits 0 with stdout JSON unchanged (premise: `cmd/ateam/main.go:651-664` prints only `written`, `backed_up`, `next_steps`). Accept: an `InitRepo` test over a symlinked `.gitignore` returns the warning and no error.
- [ ] 2.3 Mutation: drop the symlink branch so the write goes through; expect `detection` via `task mutate:check`. Generated checks: not used; the decision is one branch over the file kind (regular, link, dangling link, missing) and the examples cover each.
- [ ] 2.4 Spec delta written; `task verify` and `ateam doctor --check` green; evidence recorded here. Gate files: this change will touch none (`internal/bootstrap/`, `cmd/ateam/main.go`, `openspec/` only).

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
