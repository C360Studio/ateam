# Proposal: remove-board-807
Approved-by: Coby Leuschke (2026-12-20) sha256:eae83448a532

## Track

`design`: it edits gate files, removes a command adopting repositories can run, and touches more than one capability. A judge cannot approve it; the owner does. Options are in `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The board, its server and both webhook addresses are gone, with no replacement page** (your decision of 2026-12-19). Anyone who starts the server after upgrading gets the ordinary "unknown command" error and the help text (recommended). Alternative: a message naming the commands to use instead, kept for one release.
- **Four things the board could do have no command afterwards** (recommended): token counts per worktree, the single list of everything waiting on you, the list of judge rulings, and making or moving a card by hand. The facts behind the second and third stay on the forge and in pickup. Alternative: name one to keep, as its own issue.
- **You approve proposals only in words, in a session** (recommended). The board's Approve button was the other way. Alternative: an approve command, as its own issue.
- **Code and stored facts that only the board used go too** (recommended). The status and board output that scripts and agents read loses the judge rulings, the gate-file approval, the typed hold reasons and the full text of every spec. Alternative: keep them stored with no reader.
- **Cards made by hand on the board go with it** (settled: the owner, 2026-12-20: "uhg - please stop trying to preserve a feature that is going away in the very next issue."). ateam keeps only what it reads from a forge. Hold reasons typed on the board go too.
- **A forge chosen in the board is still used** (recommended), because it decides which server ateam talks to. To change it, commit the setting or delete the local cache. Alternative: ignore it and detect the forge again, which could switch a checkout to another repository without saying so.
- **The tests of the citation checker move out of the board's folder** (recommended), so the repository's own top-level install now brings the test runner and TypeScript. Alternative: a second small package beside the checker, with its own install step.
- **The health check stops looking for running servers** (recommended). Stop any server you have running before upgrading: an old one keeps writing the local cache. Alternative: keep the check for one release.

## Why

#807: the owner does not use the board, and `ateam usage` and `ateam state next` now answer what it was opened for. Its write routes, token check and webhooks are attack surface nobody uses, and its toolchain runs in every verification. The caller search found no live caller ([record](https://github.com/C360Studio/ateam/issues/807#issuecomment-7872115706)).

## What Changes

1. Removed with their tests: `ui/`, `internal/web`, `ateam serve`, and the Go code only they reached.
2. `Taskfile.yml` (gate file): the `ui:*` and `serve` tasks and their steps in `build`, `verify` and `test:spec`.
3. `.github/workflows/ci.yml` and `.gitea/workflows/ci.yml` (gate files): the `ui` installs and the board's browser steps. The adoption fixtures keep their own browser check.
4. Spec: nine board Requirements removed, eight changed, and two replaced under a new name because a changed Requirement cannot drop a scenario.
5. README, AGENTS.md, `.agents/` and `docs/` stop describing the board and say where usage and milestone progress are read. `ateam statusline` stays; its help names `ateam usage`.

## Scope & Non-Goals

- **Non-goals:** `ateam state board` and the MCP `board` action, which print the cached cards and stay; the `sveltekit` adoption fixture; scanner rules for adopters' Svelte, Vitest and Playwright files; archived changes and ADRs; any new command.
- #808 and #814, which this waited for, have merged.

## Definition of Done

- A fresh clone builds with Go alone; `ateam serve` exits 1 as an unknown command.
- No unreachable function is left that the board alone used, and every test that still applies has moved, not gone.
- `task verify`, `task adoption:check` and `ateam doctor --check` green; both CI jobs green on the pull request.
- The release note naming the breaking change is in the pull request description, ready for the v0.7.0 release.
- Owner's gate-file yes at the live head; change archived per the Close rule.
