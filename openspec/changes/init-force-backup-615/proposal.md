# Proposal: init-force-backup-615
Approved-by:

## Track

`quick`: `internal/bootstrap` (`InitRepo`'s backup selection and `ensureGitignore`), their tests, the docs that describe `--force`, and one existing `harness` scenario reworded. It adds no Requirement, command, flag, file or setting, and touches no gate file or boot path; the backup's write/sync/remove logic is reused unchanged, only the set of files it covers grows.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Which files `ateam init --force` backs up** (recommended: every file it replaces whose bytes differ from the template). An adopter's edits to a contract, a skill, a hook adapter or `openspec/config.yaml` are copied to `<name>.ateam-backup-<YYYYMMDD-HHMMSS>` beside the file before it is replaced, and listed under `backed_up`, as the four harness documents already are. A re-run on an untouched init makes no backups. The other option adds only the three paths the review reproduced, which leaves every other template file unprotected.
- **D2. How `init` decides a `.gitignore` entry is present** (recommended: a whole line equal to the entry once trimmed). A comment or a longer path that merely contains `.worktrees/` no longer suppresses the entry, and a `.gitignore` that exists but cannot be read fails init instead of being overwritten from empty.
- **D3. Doctor's `merge_method` advice keeps naming `ateam init --force`**, now saying it backs up each file it replaces, since with D1 that run no longer loses edits.

## Why

#615, from the 2026-12-03 whole-repository review, reproduced: after `init`, edits appended to `openspec/config.yaml`, `.agents/contracts/reviewer.md`, `.agents/skills/preflight/SKILL.md` and `AGENTS.md`; `init --force` backed up only `AGENTS.md`. `checkReviewSetup` invites contract additions, and doctor's `merge_method` warning recommends `--force`. `ensureGitignore` matches by substring and discards its read error before writing.

## What Changes

1. `internal/bootstrap/bootstrap.go`: delete `isHarnessDocument`; under `--force` back up every template file that is not a preserved client config, exists and differs (D1). `ensureGitignore` matches trimmed lines and returns a read error other than not-exist (D2).
2. `internal/bootstrap/settings.go`: warning text (D3).
3. Tests in `internal/bootstrap/backup_test.go` and `nobench_test.go`; `docs/adoption.md` and `docs/brownfield.md` describe the wider backup; the `harness` scenario *Forced init backs up hand-written harness documents* covers every replaced file and a new scenario covers the ignore entries.

## Scope & Non-Goals

- **In-bounds:** the files above and this change's spec delta.
- **Non-goals:** a symlinked `.gitignore`, which `ensureGitignore` still appends through (named in #615 but outside its Fix; follow-up issue); backing up preserved client configs, which `--force` never replaces; pruning old backups.

## Definition of Done

- A test that edits a contract, a skill, `openspec/config.yaml` and `AGENTS.md`, runs `init --force`, and finds a backup holding each edit; a mutation restoring the four-file filter gives `detection`. A test for a comment containing `.worktrees/` and for an unreadable `.gitignore`, each with a `detection` mutation.
- `task verify`, `ateam doctor --check` green.
