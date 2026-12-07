# Design: gate-branch-msg-635

Drafted in the developer run: claude, opus (`claude-opus-5-5`), medium effort.

## Context

- `internal/review/gate.go:319` calls `g.src.upToDate(ctx, g.out, branch, g.opts.Checks)` with the default branch's name (#626).
- GitHub: `upToDate` (`gate_github.go:178`) reads `rules/branches/<branch>` and calls `requires(ctx, out, all, check)` (`:198`), which has no branch. Its lines hard-code `main`: `no rule in force on main requires %s` (`:227`) and `... a head behind main could merge` (`:253`).
- Gitea: `upToDate` (`gate_gitea.go:128`) already prints `branch` in its unprotected line (`:146`) and calls `giteaProtection(rule, checks, enabled, contexts, blockOutdated)` (`:152`, `:166`, `:174`), which has no branch. Its lines hard-code `main`: no-rule (`:216`), unverified warning (`:221`), strict=false (`:224`).
- Tests: `TestGateGitea` (`gate_test.go:627`) already cites *Merge gate judges only the default branch*; its `default branch not named main` case (`:741`) covers only a pass. The `up-to-date setting off` (`:750`) and `check not required` (`:769`) cases assert `main` on the default world.
- `internal/bootstrap/mergecheck_test.go:400` asserts `no rule in force on main requires Required` with `main` as default; still true after the change.

## Goals / Non-Goals

- Goals: every rule line in `requires` and `giteaProtection` names the branch whose rules were read.
- Non-goals: verdicts, exit codes, reads, workflow filters.

## Decisions

**D1. Which lines carry the branch (recommended: a).**
(a) Pass `branch` into `requires` and `giteaProtection` and print it in all five lines above, including Gitea's unverified warning. Cost: one parameter each, five format strings. Blast radius: diagnostic text only; three `giteaProtection` call sites and one `requires` call site, all in `upToDate`. Forecloses nothing.
(b) Only the four lines #635 names. Cost: same, minus one string; leaves the Gitea warning saying `main` on `trunk`, the same defect.
Adopter seam: an adopter whose default branch is `main` sees identical text; one on another branch sees its name. Anything matching the old text on a non-`main` repository (none in this repository) would need its pattern updated. Doing nothing keeps the misleading lines.

## Preserved behaviour

Every verdict and exit code; the order and count of lines; `main`-default output byte-identical.

## Risks / Trade-offs

- None beyond text; the test asserts both the branch name present and `main` absent so a half-fix is caught.

## Migration Plan

None.

## Open Questions

None needing an owner ruling beyond D1's recommended option.
