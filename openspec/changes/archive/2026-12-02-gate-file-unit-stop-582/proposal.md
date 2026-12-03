# Proposal: gate-file-unit-stop-582
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:d42b98cee477

## Track

`quick`: it adds no Requirement and changes no spec scenario (no scenario names the end-the-run list; the shipped-text test cites *Judge approvals under the hold-my-beer opt-in*), touches no capability under `openspec/specs/`, adds no exported surface (two sentences of the shipped coordinator contract change; no command, flag or file is added), and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Under hold-my-beer, a unit touching a gate file stops only that unit** (recommended). The coordinator asks you for that unit's proposal approval, and later for the `gate-change-approved` its developer run posts on your yes, and keeps routing every other unit while it waits. Before this, the contract told it to end the whole run as soon as any unit touched a gate file, abandoning the other units' judges and developer runs.
- **"A unit touches a gate file" leaves the end-the-run list.** The run still ends when a judge answers "cannot decide", `main` CI goes red, or the milestone it started on is finished.
- **Nothing else changes:** you still approve every gate-file change and release yourself, and coordinate step 3 still releases a gate-file pull request last and no other while it waits for your approval.

## Why

#582: on 2026-12-02, coordinating v0.4.13, #554 (PR #581) turned out to need a change under `internal/review/` while four other units had judges ruling and a developer run claiming. The contract's last hold-my-beer sentence said to end the run; the owner ruled "no need to end entire run; just need to ask human". The same paragraph already says "A change touching a gate file and a release still stop for the owner", which covers the actual need.

## What Changes

1. `.agents/contracts/coordinator.md` and its shipped copy in `internal/bootstrap/templates.go` (kept equal by `TestInitShipsJudgeContract`): the gate-file sentence says it stops that unit and the coordinator keeps routing the others; the end-the-run sentence drops the gate-file trigger.
2. `internal/bootstrap/coordinator_test.go`: the two literals follow.

## Scope & Non-Goals

- **In-bounds:** the three files above.
- **Non-goals (issue's *Not asked*):** who approves a gate-file change; the other end-the-run triggers; coordinate skill step 3's merge order; the default-mode paragraph, which already stops a unit, not the run, at a gate-file change.

## Definition of Done

- The shipped-text test asserts the new sentences; a non-destructive mutation putting the gate-file trigger back into the template's end-the-run sentence shows `detection`; parity keeps the repository file equal to the template.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
