# Tasks: init-gitignore-symlink-671

## 1. Approval

- [x] 1.1 Owner approves the proposal: judged under hold-my-beer by codex (gpt-6-astra, medium) at sha256:ca564fff3af7, D1 and D2 approved, quick track confirmed (https://github.com/C360Studio/ateam/pull/682#issuecomment-7483202013).

## 2. Implementation

- [x] 2.1 `ensureGitignore` checks `.gitignore` with `os.Lstat` first; a link (live or dangling) that lacks an entry yields a warning naming the link and the missing lines and writes nothing (premise: `bootstrap.go:198-225` reads then `os.WriteFile`s through the link; `os.ReadFile` on a dangling link returns not-exist, so today init creates the target). Accept: a link whose target lacks `.worktrees/` leaves the target's bytes and the link unchanged; a dangling link leaves no target file; a regular file still gains the entries; a link with every entry yields no warning.
- [x] 2.2 `InitResult` gains `Warnings`; `ateam init` prints each on stderr as `ateam init: warning: <text>` and exits 0 with stdout JSON unchanged (premise: `cmd/ateam/main.go:651-664` prints only `written`, `backed_up`, `next_steps`). Accept: an `InitRepo` test over a symlinked `.gitignore` returns the warning and no error.
- [x] 2.3 Mutation: drop the symlink branch so the write goes through; expect `detection` via `task mutate:check`. Generated checks: not used; the decision is one branch over the file kind (regular, link, dangling link, missing) and the examples cover each.
  Evidence (`ateam mutate`, overlay), all `detection` against `TestEnsureGitignoreNeverWritesThroughSymlink`: `if link` → `if false && link` fails with `want its bytes unchanged` (live link) and with `dangling link's target was created`; `if len(add) == 0` → `if false && …` fails with `want none` (link with every entry). Oracles are literal target bytes and literal warning lines.
- [x] 2.4 Spec delta written; `task verify` and `ateam doctor --check` green; evidence recorded here. Gate files: this change will touch none (`internal/bootstrap/`, `cmd/ateam/main.go`, `openspec/` only).
  Evidence at `5621731`: `task verify` exit 0 (after `npm ci` in `ui/`); `ateam doctor --check` exit 0. The spec delta is applied to `openspec/specs/harness/spec.md` at archive (task 3.1).

## 3. Close

- [x] 3.1 After the approving review record (codex review-pr-682-1796649773, APPROVE at `1281e8f`): archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
