# Proposal: init-gitignore-symlink-671
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:ca564fff3af7

## Track

`quick`: it adds no Requirement (one scenario on the existing `harness` Requirement *Agent initialization and configuration parity*), touches one capability, adds no command, flag, setting or output key (one stderr warning line), and touches no gate file, boot path or durability path (`internal/bootstrap/bootstrap.go`, `cmd/ateam/main.go` and tests only).

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. When `.gitignore` is a symbolic link, init leaves it alone and warns** (recommended). If the repository's `.gitignore` is a link (for example to an ignore file several repositories share) and it lacks one of the lines init adds, `ateam init` no longer writes into the file the link points at. It keeps the link and its target unchanged, finishes the rest of init and exits 0, and prints one warning naming the link and the exact lines to add yourself. A team that shares ignore rules on purpose keeps them shared; until someone adds the lines, `git status` shows `.ateam/` and `.worktrees/` as untracked. The other options: **refuse**, where init fails naming the link, after it has already written its other files, and keeps failing until you remove the link or add the lines; or **replace**, where init swaps the link for a regular file with the shared lines plus its own, as `--force` already does for a linked `AGENTS.md`, which silently ends the sharing for that repository.
- **D2. A link whose target is missing is treated the same way** (recommended). Today a dangling `.gitignore` link makes init create the file the link points at, which may be outside the repository. Under D1 init warns and creates nothing. The other option is to replace a dangling link with a regular file, since nothing is shared yet.

## Why

#671, a `Non-blocking:` finding from the review of #664 (#615): `ensureGitignore` (`internal/bootstrap/bootstrap.go:198`) reads `.gitignore` and calls `os.WriteFile`, which follows a symlink, so `ateam init` rewrites the link's target. `InitRepo` already refuses to write through a symlinked template file (`bootstrap.go:95-100`, #168); `.gitignore` has no such check.

## What Changes

1. `ensureGitignore` checks `.gitignore` with `os.Lstat` before reading; for a link that lacks an entry (or whose target is missing) it returns a warning instead of writing.
2. `InitResult` carries the warning; `ateam init` prints it on stderr as `ateam init: warning: …` and still exits 0. The JSON on stdout is unchanged.
3. Tests and a scenario on the harness Requirement.

## Scope & Non-Goals

- **In-bounds:** the two files above, their tests, this change's spec delta.
- **Non-goals:** a symlinked `.gitignore` that already has every entry (read through, nothing written, no warning, as today); `.git/info/exclude` as a fallback; any other file init writes.

## Definition of Done

- A test in which a symlinked `.gitignore` whose target lacks an entry leaves the target's bytes unchanged and yields the warning, shown able to fail by `task mutate:check` (`detection`); a dangling link creates nothing.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
