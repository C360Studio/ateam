# Proposal: agy-disabled-bucket-804
Approved-by:
Judged-by: codex (gpt-6.3-astra, medium) sha256:c34f5ca17f53

## Track

`quick`: no design trigger applies. It changes scenarios of one existing Requirement (harness), adds no Requirement, setting, flag or command, and touches no gate file, boot path or durability path. It adds one optional field to a usage window; the Go types are under `internal/`, and `/api/usage`, which carries the field until #807 removes the server, has no known reader but ateam's own board.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **In the usage reading, a limit Antigravity marks as disabled is marked disabled, with no percentage and no reset time, and the other limits keep their figures** (recommended). Today one such limit makes the whole Antigravity reading "unknown". Antigravity still sends "100% remaining" beside the disabled mark; ateam drops that number, because showing "100% left" while the weekly limit is used up would mislead. Alternative: leave the disabled limit out of the list; smaller, but the limit then looks as if it does not exist, and the issue asks for it to be shown.
- **Only Antigravity's own disabled mark counts** (recommended). A limit with no reset time and no such mark still makes the whole reading "unknown" with its reason, as now. Alternative: treat any missing reset time as disabled; that would hide a real change in Antigravity's output.
- **The board is not changed** (recommended). Until #807 removes it, the old usage panel may show that one limit as "unknown" with "reset unknown" instead of "disabled"; the other limits show correctly. `ateam usage` (#806) will print "disabled". Alternative: teach the panel the word now; that is work on a page about to be deleted.

## Why

#804: `agy usage --json` (1.6.1, recorded 2026-12-19) returns `"disabled":true,"remaining_fraction":1` and no `reset_time` for the Claude and GPT five-hour limit once the weekly limit is used up. `parseAntigravity` requires `reset_time` on every bucket, so three good readings are lost.

## What Changes

1. `internal/usage/usage.go`: `Window` gains `disabled`, omitted when false.
2. `internal/usage/antigravity.go`: a bucket with `disabled: true` becomes a window with its group, name and `disabled`, and no figure or reset time. Its other checks stay: the fraction must be 0 to 1 and a reset time, when sent, must be valid; only a missing reset time is allowed.
3. Go tests on the recorded 1.6.1 output and on malformed disabled buckets.

## Scope & Non-Goals

- **Non-goals:** showing Antigravity's explanation text, the Codex and Claude Code readers, read speed (#805), printing usage in the CLI (#806), any change under `ui/` or `internal/web`, which #807 removes.

## Definition of Done

- The recorded output reads `ok` with three figures and their reset times, and one disabled window with neither.
- Every malformed output rejected today is still rejected, including a missing `reset_time` without the disabled mark, and a disabled limit with an invalid fraction or a malformed reset time.
- Mutants that drop the disabled handling, keep its figure, or skip its remaining checks fail the test (`task mutate:check`).
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
