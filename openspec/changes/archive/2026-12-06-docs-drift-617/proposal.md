# Proposal: docs-drift-617
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:f0c2e9fb864f

## Track

`quick`: documentation, one CLI message string and one wording test. It adds no Requirement (the one spec edit adds the existing `queue` key to an existing Requirement's key list), touches one capability, adds no command, flag, file or setting, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. What `ateam init` tells Codex users about hook approval** (recommended: once in the main checkout). The `next_steps` text `ateam init` prints changes from "run codex in each checkout or worktree" to "in the main checkout, which covers its worktrees; each separate clone needs its own", matching `docs/adoption.md` and `internal/bootstrap/codextrust.go`. No test pins that string today, so a new test in `cmd/ateam` pins the corrected sentence. The other option rewords it with no test.
- **D2. Which release the README installs** (recommended: the newest tag, `v0.4.15` today). The README's `go install …@v0.4.11` and its sample `ateam version` output name the newest published release when this lands. The other option installs `@latest`, which never goes stale but stops showing a pinned install.

## Why

#617, from the 2026-12-03 whole-repository review: since #590 a session in the default-branch checkout writes no writer lease, yet the docs still say `before-prompt` refreshes it and tell a task-assigning daemon that `none` means free; several other doc lines no longer match the code (herdr pane id, Codex hook trust, skill count, compaction claim, mode wording, team-settings keys, Gate 1 list).

## What Changes

1. `docs/hook-flow.md`: `before-prompt`/`turn-end` rows and the lease paragraph say no lease is written on the default branch; the `HERDR_*` "ignored" sentence becomes "`HERDR_PANE_ID` is recorded" as line 51 says; `ateam state mode <level>` becomes `ateam state mode on|off`.
2. `docs/adoption.md` writer-state table: `none` in the default-branch checkout does not mean free, since a live session there writes no lease.
3. `cmd/ateam/main.go` init `next_steps` per D1, with its test.
4. `README.md`: eight skills in the tree comment; compaction defaults for the three CLIs that have the setting (`agy` has none); install tag per D2.
5. `docs/daily-use.md`: `ateam state mode on|off`.
6. `openspec/specs/harness/spec.md` *Committed team settings file*: key list adds `queue`.
7. `.agents/protocol.md` Gate 1 adds `ui:build`, which `task verify` runs; `bench:selftest` is gone since #565, so it is not added.

## Scope & Non-Goals

- **In-bounds:** the files above and the new wording test.
- **Non-goals:** the lease behaviour itself; the shipped protocol template (it carries no Gate 1 list).

## Definition of Done

- Each line in #617 corrected; the D1 test fails on the old string.
- `task verify` and `ateam doctor --check` green.
