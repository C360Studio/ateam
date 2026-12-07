# Proposal: cleanup-476
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:df9826ae0394

## Track

`quick`: it adds no Requirement (it drops one clause from the existing `harness` Requirement *Board state and authenticated API access*), touches one capability, adds no exported surface an adopting repository can reach (`internal/` packages and the embedded board only), and, under the recommended D1, touches no gate file, boot path or durability path. If you choose D1's other option the change touches `internal/review/` (a gate file), moves to the `design` track and gets a `design.md` before work starts.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. The review gate's test-only record helper stays** (recommended). Nothing in the merge gate changes and you are not asked for a gate-file approval at the end. The helper is a two-line seam its boundary-table test uses to state which reviewer a record belongs to; the gate applies the same rule inline. The other option deletes it and points that test at the gate's record parser instead: the same coverage, but the pull request then needs your gate-files yes naming its last head, and the change takes the design track.
- **D2. The board's unused pickup-prompt formatter is removed, with its spec clause** (recommended). Nothing on the board changes: the board shows the five handoff fields one by one and never used the formatted block; the command line's own formatter, which pickup prints, stays. The other option keeps the unused function and its test.
- **D3. The board's pull-request matching follows the command line's rules** (recommended). The board decides a worktree's merge status with its own copies of "same commit" and "which pull request number"; they now read ids and commit prefixes exactly as the command line does, pinned by a table of literal cases. The other option moves that classification into the server's state payload so the board holds no copy: a new payload field and more code for no observed bug.

## Why

#476, from the whole-repository review at `review/whole/2026-11-28-7629666`: exported functions with no callers, tests whose oracle reuses production's rules, a board copy of Go helpers that differs in edge cases, and a comment the code contradicts. `internal/bench` items are gone with #565.

## What Changes

1. `internal/state`: delete `IsHandoffStale` and `HasNonHeadDriftHandoffStaleness` (no callers) and `ResolveActiveAgent` (test-only; its test calls `ResolveActiveAgentForSession`).
2. `internal/hook/hook.go`: the `Handle` comment stops claiming no subprocesses (session-start runs `ps`, and `lsof` on darwin).
3. `internal/state` tests: literal expected tables from the spec scenarios for `ScanHolds` and for `MergeForgeCards`' prune/keep rules; the fuzz and property tests stay as crash and consistency checks and stop calling their models independent oracles.
4. `ui/src/lib/board.ts`: D2 and D3.

## Scope & Non-Goals

- **In-bounds:** `internal/state`, `internal/hook/hook.go`, `ui/src/lib/board.ts` and their tests, this change's spec delta.
- **Non-goals:** per the judge's ruling on #477 (issue #477, comment 7483188177), nothing the dormant `ateam review check` path reaches is deleted or moved: `internal/review` `record.go`, `forge.go` `ReadPullRequest`/`ReadComment`/`verifyDefaultBase`, `repository.go` `BaselinePolicy`, `cmd/ateam/review.go` `reviewCheck`, and the `review:check` task. Under D1, nothing in `internal/review/` changes at all.

## Definition of Done

- New literal-table tests shown able to fail by `task mutate:check` (`detection`); board table test fails on the old TS helpers.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
