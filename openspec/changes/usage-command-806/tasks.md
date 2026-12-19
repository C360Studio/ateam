# Tasks: usage-command-806

## 1. Approval

- [x] 1.1 Owner approves `proposal.md` and `design.md`.

## 2. Implementation

- [x] 2.1 Merge `main` once #809 (#804) and #810 (#805) have landed (premise: both modify *Subscription usage readings*, and design D8 writes this change's delta on their combined text). Accept: the delta differs from `main`'s Requirement only in the host list and the dropped `gemini` clause; any other difference is rebuilt from `main` and sent back for approval.
- [x] 2.2 D7: drop `gemini` from the report (premise `internal/usage/usage.go:92` `readAll`; `internal/web/usage_test.go` and `ui/e2e/usage.spec.ts` expect it). Accept: the report lists exactly claude, codex, antigravity, and a mutant restoring the entry is a `detection`.
- [x] 2.3 D1-D5, D9: `ateam usage [--json]` (premise `cmd/ateam/main.go:68` has no `usage` case). Accept: table tests with literal expected lines for each spec scenario, the 0, half-cell, 100 and above-100 bar boundaries, and the instant a reset passes; each missing value prints its literal reason, and an expired window's line holds no `%`; `ateam usage --bogus` exits 2 and starts no `agy`; `--help` is in `TestHelpExitsZeroWithNoEffect` and `TestUsageNamesEveryCommand`; mutants that print the remaining share, skip the passed-reset check, drop a reason, or print a bar for a disabled or figureless window are `detection`.
- [x] 2.4 D6: milestone lines on CLI and MCP `next` (premise `internal/state/queuecheck.go:35` holds the counts; `cmd/ateam/main.go:609` and `internal/mcpserver/server.go:502` print `Format()`). Accept: literal expected text for open, empty, missing and failed reads on both paths; a mutant reading a missing snapshot as no milestones is a `detection`.
- [x] 2.5 Docs: README command table, `docs/daily-use.md`, `docs/adoption.md` (status line section names the command), `docs/mcp.md`, top-level and `state` help.
- [x] 2.6 `task verify` and `ateam doctor --check` green; real `ateam usage` output, mutation evidence and the generated-checks decision recorded here.
- [x] 2.7 Review round 1, finding 1: `FormatMilestones` trusts the snapshot only when the active forge target is the one last synced. Accept: CLI and MCP tests with literal output and exit or error status for none open, never read, failed read, a failed sync of the same repository, and of another one.
- [x] 2.8 Review round 1, finding 2: control characters in forge and service text are escaped in every text field of `ateam usage` and of `next`, before widths are measured; `--json` is unchanged.
- [x] 2.9 Review round 1, non-blocking: 7.5% used rounds the same from a used percent and from a remaining fraction.
- [x] 2.10 Review round 2: a forge read whose target changed before it was recorded is dropped, cards and milestones together, at the one method every sync writer calls (`PublishForgeRead`). Accept: best-effort, explicit and refresh syncs, with the target changed during the milestones call, store nothing of the old repository, report the dropped read, and leave the new target due, so the next call reads it.
- [x] 2.11 Review round 3, finding 1 (judge ruling, PR #812 comment 7871509150): one identity, `forgeTargetKey`, taken from the config fetched, for comparison, storage and freshness. The URL path keeps its case, scheme and host are folded, GitHub's default address is filled in, and a key written while paths were lowercased never matches. Accept: sequential and in-flight switches between two mounts differing only in case, and between two repositories, never show the old counts.
- [x] 2.12 Review round 3, finding 2: `Refresh` with sync saves local state before the fetch and writes nothing captured before it afterwards; a superseded read, its provider removed included, changes no cards, milestones, freshness or settings. Accept: the 2.11 cases for every writer in `internal/state`, with the target set in `.agents/ateam.json`, on the board and by the git origin.

### Evidence

- 1.1: judged, not owner-approved: PR #812 comment 7870119444.
- 2.1: merged `main` at `800b7fc`. The delta differs from `main`'s Requirement only in the host list and the dropped `gemini` clause; the judged digest `sha256:c559f3997648` is unchanged.
- 2.2: `TestReadAllListsThreeHostsInOrder`, the server tests and the browser journey expect exactly claude, codex, antigravity; a mutant restoring a `gemini` entry is a `detection`.
- 2.3: `TestFormatUsage` holds hand-written lines for each scenario, the bar boundaries (0, 2.4, 2.5, 100 and 120 percent) and a reset one second ahead and at the instant; `TestUsageCommand` runs the command against a fake `agy` and shows a refused argument starts no `agy`.
- 2.4: `TestFormatMilestones`, `TestStateNextUnresolvedMilestoneFails` (CLI) and `TestMCPNextAndQueueCheckMatchCLI` (MCP) hold the same literal lines.
- Mutants, all `detection` (`ateam mutate`): print the remaining share; skip the passed-reset check, or pass at the instant; drop the reason of a figureless window, a missing reset and an unknown host; draw a bar for a figureless or a disabled window; ignore the disabled mark; accept an extra argument; round the bar down; read a missing snapshot, or a failed read, as no milestones; drop the lines from the CLI, and from MCP.
- Generated checks: not used. Each line is the first matching case of a fixed list over one window, with no grammar, round-trip law or history; the tests name every case and the boundary between each pair.
- 2.6: every `task verify` step, run as parallel groups rather than through the one target, `task ui:e2e` (24 journeys) and `ateam doctor --check` pass. Real `ateam usage` and `ateam state next` output from the built binary is in the PR #812 description; `ateam usage` took 2.0 s.
- 2.7: `TestStateNextMilestoneReads` (CLI) and `TestMCPNextMilestoneReads` (MCP). 2.8: `TestNextReportEscapesForgeText`, `TestFormatUsage` and the same two caller tests for the sync warning. 2.9: two tie rows in `TestFormatUsage`.
- Round 1 mutants, all `detection`: no target check (CLI, then MCP); a raw milestone title, unavailable reason, window label, host reason, and MCP sync warning; the subtraction left unrounded.
- 2.10: `TestForgeReadDroppedWhenTargetChanges` (the three writers in `internal/state`) and `TestPublishForgeReadTargets`. The board's sync in `internal/web` calls the same method and has no test of its own, since #807 removes it. Mutants, all `detection`: no target check; the blank API address not filled; an unconfigured provider's read left unlabelled; the dropped read not reported by the best-effort sync.
- 2.11 and 2.12: run first against `e67515a`, `TestForgeTargetSwitch` failed 20 of 36 cases: all 18 between the two mounts, and refresh with sync in flight from settings and from origin. `TestLegacyPathTargetNeedsFreshRead` and `TestForgeTargetKeyFields` failed too. All pass now, with `TestForgeReadDroppedWhenProviderRemoved`.
- Round 3 mutants, all `detection`: path case folded; the legacy key form kept; the GitHub address not filled in; host case kept; no drop; no freshness check; captured settings written after the read; the read stored under the configured target instead of its own; a removed provider's read accepted.

## 3. Close

- [ ] 3.1 After the approving review record, merge `main`, then archive this change in a document-only commit.
