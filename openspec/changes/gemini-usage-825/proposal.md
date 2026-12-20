# Proposal: gemini-usage-825
Approved-by: cglusky (2026-12-20) sha256:9dc33e49795d

## Track

`quick`: no design trigger applies. It changes scenarios of two existing Requirements of one capability (harness) and adds no Requirement, setting, flag or command. It touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **From Antigravity, ateam reads only the Gemini limits** (recommended; you leaned this way on 2026-12-20). `ateam usage` shows two Antigravity lines instead of four. This ends two things: you no longer see Antigravity's Claude and GPT limits in ateam (Antigravity's own usage screen still shows them), and the coordinator no longer holds a Claude or GPT run started through Antigravity when that limit is spent, so such a run would start and fail or stall. ateam's own model list has only Gemini models for Antigravity, so this concerns only a run you ask for by name. Alternative: keep all four lines; the next decision alone would also repair today's fault.
- **A Gemini limit that arrives without a reset time is still shown, with its percentage and "reset unknown"** (recommended). Dropping the other group repairs today's fault, but the same gap on a Gemini limit would still turn the whole Antigravity reading into "unknown". It has not been seen on a Gemini limit; allowing it removes a check rather than adding one. A spent limit without a reset time holds no run, as the coordinator's rule already says. Alternative: leave it as "unknown" until it happens.
- **Nothing in the other group can spoil the Gemini figures** (recommended). ateam no longer checks that group's limits at all. If Antigravity renames or leaves out the Gemini group, the reading says "unknown" and why. Alternative: keep checking the group and throw it away afterwards; a fault there would again hide the Gemini figures.
- **The "disabled" mark stays** (recommended). It was added for a Claude and GPT limit, but Antigravity's explanation, that the five-hour limit does not apply once the weekly one is spent, names no group. Without the mark, a Gemini five-hour limit in that state would read "0% used" while the week is spent. Alternative: remove it and accept that wrong figure.

## Why

#825: on 2026-12-20 Antigravity 1.6.1 sent its two Claude and GPT limits without a reset time, and ateam then showed no Antigravity figure at all. A second reading the same day had the same shape.

## What Changes

Every reader of the Claude and GPT group on `main`, and what becomes of it:

1. `internal/usage/antigravity.go`: keeps only the group `Gemini Models`; a missing reset time is left out of the window, as one Antigravity sends as "never used" already is.
2. `ateam usage` and `ateam usage --json`: no code change; they print what the reader returns.
3. `.agents/skills/coordinate/SKILL.md` step 5, the launch hold, and `internal/bootstrap/coordinator_test.go:842`, which pins its text: Antigravity's limits count for Gemini runs only.
4. `docs/daily-use.md` section 7, and two scenarios in the harness spec.
5. Tests and recordings in `internal/usage` and `cmd/ateam/usage_test.go`. The board's panel and its test also name the group; #807 deletes them first.

## Scope & Non-Goals

- **Non-goals:** the Claude Code and Codex readers, the shape of the JSON, the hold's other rules, and the board.
- Lands after #807 (PR #817); no code is written before that merge and the coordinator's message. The usage spec text here starts from #807's wording, so approval holds if #807 lands as proposed.

## Definition of Done

- With the output in #825, text and JSON show the two Gemini limits with their figures and reset times, and nothing Antigravity did not send.
- A Gemini limit without a reset time keeps its figure, and the other one keeps both.
- Every other malformed Gemini limit, and a missing Gemini group, still reads "unknown" with its reason.
- Tests use the real output with expected values copied by hand; mutants that keep the other group, or require the reset time again, fail them.
- No code, spec, doc or skill names the dropped group, except recorded output and the tests that prove it is ignored.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
