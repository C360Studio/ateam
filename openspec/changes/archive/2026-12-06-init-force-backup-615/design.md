# Design: init-force-backup-615

Drafted with the read-only `design` skill by claude (opus, medium), the developer run on PR #664; every `file:line` below was opened at `2e6fb11`.

## Context

- `internal/bootstrap/bootstrap.go:49-56` `isHarnessDocument` names four paths: `AGENTS.md`, `CLAUDE.md`, `.agents/protocol.md`, `.agents/rules-index.md`. Added by #152 (`git log -S isHarnessDocument`: `1114218`).
- `bootstrap.go:71-87`: under `--force`, before any template write, each of those four is passed to `backupHarnessDocument`; the first error returns with the backups made so far and nothing written.
- `bootstrap.go:147-192` `backupHarnessDocument`: reads the file (not-exist means no backup), skips bytes equal to the template, writes `<rel>.ateam-backup-<stamp>` with `O_EXCL` (a collision fails init), syncs and closes it, removes a partial copy on error, then syncs the directory (`syncDir`, `:194-205`).
- `bootstrap.go:88-126`: the write loop. `preserve := !opts.Force || isClientConfig(rel)` (`:90`); preserved files are created only when absent (`O_EXCL`, `:103`); every other existing file is truncated (`O_TRUNC`, `:101`) or, if a symlink, removed and recreated (`:104-110`).
- `internal/bootstrap/mcp.go:16-23` `isClientConfig`: five client files `--force` never replaces.
- So under `--force` today, 46 template files are written on a fresh repository (probe: `go run ./cmd/ateam init` into an empty directory) and 41 of them (46 less five client configs) are replaced if present, but only four are backed up first. Contracts, skills, adapters and `openspec/config.yaml` are truncated with no copy.
- `internal/bootstrap/review.go:270-275` `matchingReviewFile` accepts contracts that extend the canonical text, so adopters are invited to edit `.agents/contracts/*`.
- `internal/bootstrap/settings.go:41`: doctor's `merge_method` warning says `run ateam init --force`.
- `cmd/ateam/main.go:634-639`: init prints `backed_up`, and its `next_steps` says "replaced hand-written harness documents are listed under backed_up".
- `bootstrap.go:207-225` `ensureGitignore`: `os.ReadFile` error discarded (`:209`), entries matched with `strings.Contains` (`:213`), then `os.WriteFile` of the old text plus missing entries.

## Goals / Non-Goals

- **Goal:** the existing guarantee (a differing file is durably copied before `--force` truncates it, and a failed copy stops init before any write) holds for every file `--force` replaces, not four.
- **Goal:** `.gitignore` entries are detected by whole line, and a read failure stops init instead of rewriting the file from empty.
- **Non-goals:** a symlinked `.gitignore` (written through; follow-up issue); backups for client configs, which are never replaced; pruning or rotating backups; any new flag.

## Decisions

### D1. Which files get the backup (recommended: a)

- **(a) Every replaced file.** Delete `isHarnessDocument`; the backup loop skips only `isClientConfig` paths, the same predicate the write loop uses to preserve, so "replaced" and "backed up if differing" are the one set. Cost: about five lines; existing helper unchanged. Blast radius: a `--force` on a customised repository now leaves up to 41 `*.ateam-backup-*` files instead of four, beside skills and adapters; a backup failure on any of them (collision, read, sync) now stops init where it used to overwrite. Forecloses nothing.
- **(b) Add the reproduced paths** (`.agents/contracts/`, `.agents/skills/`, `openspec/config.yaml`) to the list. Cost: similar. Leaves adapters, hook files and any template added later replaced without a copy, and the list must be kept in step by hand.
- **Adopter seam:** an adopter needs to know only that `--force` copies each differing file it replaces to `<name>.ateam-backup-<YYYYMMDD-HHMMSS>` and lists it under `backed_up`. Backup names do not end in `.md`/`.toml`/`.json`, so no host loads them as a skill, command or config. If they do nothing, the backups stay as untracked files until they move their edits back and delete them.

### D2. How a `.gitignore` entry is detected (recommended: a)

- **(a) Trimmed whole-line equality,** and return any read error other than not-exist. Cost: a split loop. A line `/.worktrees/` or `.ateam` (no slash) is not counted, so the entry is appended alongside it: harmless duplication.
- **(b) Parse gitignore semantics** (leading `/`, missing trailing slash, negation). Cost: a parser for a cosmetic difference; rejected by the Ponytail ladder.
- **Adopter seam:** none to learn; an unreadable `.gitignore` now fails init with the path and error instead of being replaced.

### D3. Doctor's advice (recommended: a)

- **(a) Keep `ateam init --force`,** worded "which backs up each differing file it replaces", and the `next_steps` line in `cmd/ateam/main.go:639` likewise.
- **(b) Drop the `--force` advice** and say only "edit its Close step". Safer under the old behaviour, but under D1 the forced run loses nothing and is the one-command fix.

## Risks / Trade-offs

- More backup files after a forced run (D1); they are the price of not losing edits.
- More ways for `--force` to stop early (any backup failure); intended, since stopping keeps every file intact.
- Backup bytes of a symlinked file are the target's (unchanged behaviour, `:104-110`), now for every file.

## Migration Plan

None: no setting, flag or file format changes. Documentation (`docs/adoption.md:10,22,232`, `docs/brownfield.md:48`) describes the wider backup.

## Open Questions

None needing an owner ruling beyond D1-D3, which `proposal.md` lists with their recommended options.
