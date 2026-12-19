# Proposal: agy-disabled-bucket-804
Approved-by:

## Track

`quick`: no design trigger applies. It changes scenarios of two existing Requirements in one capability (harness), adds no Requirement, setting, flag or command, and touches no gate file, boot path or durability path. The one new optional field in `/api/usage` is read only by ateam's own page; the Go types are under `internal/`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A limit Antigravity marks as disabled is listed as "disabled", with no percentage and no reset time, and the other limits keep their figures** (recommended). Today one such limit makes the whole Antigravity row read "unknown". Antigravity still sends "100% remaining" beside the disabled mark; ateam drops that number, because showing "100% left" while the weekly limit is used up would mislead. Alternative: leave the disabled limit out of the list; smaller, but the limit then looks as if it does not exist, and the issue asks for it to be shown.
- **Only Antigravity's own disabled mark counts** (recommended). A limit with no reset time and no such mark still makes the whole row read "unknown" with its reason, as now. Alternative: treat any missing reset time as disabled; that would hide a real change in Antigravity's output.

## Why

#804: `agy usage --json` (1.6.1, recorded 2026-12-19) returns `"disabled":true,"remaining_fraction":1` and no `reset_time` for the Claude and GPT five-hour limit once the weekly limit is used up. `parseAntigravity` requires `reset_time` on every bucket, so three good readings are lost.

## What Changes

1. `internal/usage/usage.go`: `Window` gains `disabled`, omitted when false.
2. `internal/usage/antigravity.go`: a bucket with `disabled: true` becomes a window with its group, name and `disabled`, and no figure or reset time. Its other checks stay: the fraction must be 0 to 1 and a reset time, when sent, must be valid; only a missing reset time is allowed.
3. `ui/src/lib/usage.ts`, `UsagePanel.svelte`: a disabled window reads `disabled`, with no reset text.
4. Tests on the recorded 1.6.1 output (Go), the panel (Vitest) and the browser journey's fixture.

## Scope & Non-Goals

- **Non-goals:** showing Antigravity's explanation text, the Codex and Claude Code readers, read speed (#805), the dashboard (#806).

## Definition of Done

- The recorded output reads `ok` with three figures and their reset times, and one disabled window with neither.
- Every malformed output rejected today is still rejected, including a missing `reset_time` without the disabled mark, and a disabled limit with an invalid fraction or a malformed reset time.
- Mutants that drop the disabled handling, keep its figure, or skip its remaining checks fail the test (`task mutate:check`).
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
