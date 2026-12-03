# Proposal: dogfood-friction-547
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:ae673faea7e0

## Track

`design`: D3 changes what the session-start hook writes (a boot path) and adds two `harness` Requirements. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A corrected handoff posts a new comment, and the instructions say so** (D1). When a run reruns its handoff to fix it, the pull request gets a second handoff comment, as today; the handoff skill and developer contract now say the newest one is the record and that skipping the post is never a correction. Comments are not edited in place.
- **Claiming work creates a branch that does not track main** (D2). The protocol's claim step gives the exact command, with no tracking, and pushes with tracking on the first push. Branches that already track main are fixed by their owners once.
- **A session in the main checkout holds no writer lease there** (D3). When a coordinator or developer starts in the main checkout and then moves to its worktree, it no longer leaves a lease behind on main, so later runs stop seeing "another writer may be active" there and the "your lease is in another checkout" warning works again. Two sessions both editing main directly lose that warning; the protocol already forbids it.
- **The test-to-spec check in a fresh worktree says how to fix itself** (D4). When the UI packages are not installed, it says to install them in the UI folder instead of a bare node error. Nothing installs them for you.
- **Only an explicit hold line marks a task blocked** (D5). The word "blocked" or "hold" in a task's own text no longer shows a blocked caveat in the change queue. Halt, red, won't-do and still-open words keep working as today.
- **A pending exit from the checks wait is read as pending** (D6). The developer contract and coordinator skill say that exit code means a check has not finished, not that it failed.

## Why

#547 and its comments: dogfood friction seen in the v0.4.11 and v0.4.12 coordinate runs (PRs #545, #546, #551).

## What Changes

1. `.agents/skills/handoff/SKILL.md`, `.agents/contracts/developer.md` and their templates: D1, D6.
2. `.agents/protocol.md`, `.agents/skills/coordinate/SKILL.md`, `.agents/skills/pickup/SKILL.md` and their templates: D2, D6.
3. `internal/hook/hook.go`: D3. `internal/testspec/check.go`: D4. `internal/state/openspec.go`: D5.
4. Harness spec: two ADDED Requirements (D3, D5).

## Scope & Non-Goals

- **In-bounds:** the files above, their tests and templates, and this change's spec delta.
- **No change:** item 4 (installed binary older than HEAD, expected) and item 6 (herdr CLI, shipped by #558).
- **Split (Open Question 1, ruled by a judge on PR #590):** item 8, the gate-files check reading a pull request's file list before it reflects a push, is filed as its own issue because its fix edits a gate file.
- **Non-goals:** a new `ateam` command; editing forge comments; rewriting existing branches' upstreams.

## Definition of Done

- Hook tests: no lease written or refreshed on the default branch (configured and fallback names), unchanged on a feature branch and detached; spec-queue table rows for prose "blocked"/"hold" (no caveat) and `Hold:` (BLOCKED); a test-spec test for the missing-`typescript` message; shipped-text tests for D1, D2, D6. `task mutate:check` `detection` on the D3 condition and the D5 removal.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
