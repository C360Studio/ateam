# Proposal: implemented-by-agents-455
Approved-by: Coby Leuschke (2026-11-28) sha256:88067989c1a6

## Track

`design`: it touches a gate file (`internal/review/gate.go`) and adds a `model-review` Requirement. Detail and options: `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **When a pull request names more than one implementing agent, every one of them is checked (D1).** Today only the first `agent (model, effort)` on the `implemented-by:` line counts, so the reviewer is compared with that run alone and a second agent's stronger run is never read. After this change each group on the line is an implementing run: the reviewer must be not weaker than all of them, and `ateam review request` offers reviewers eligible against all of them.
- **An agent named on that line without its model and effort is a finding (D2).** Today any extra agent name on the line, even in prose, quietly turns off the different-agent rule. After this change the merge check asks for that agent's `(model, effort)`; it never guesses which agent wrote code.
- **With `cross_provider` on, the reviewer must be an agent that implemented nothing (D3).** Today a line naming two agents skips the rule, so claude may review work claude and codex wrote. After this change the reviewer must differ from every implementing agent; if all three agents implemented, no agent can review and the check says so.
- **The rule goes in a new spec Requirement rather than the long merge-gate one the next three gate-file fixes also edit (D4).**

## Why

#455, from the whole-repository review at `review/whole/2026-11-28-7629666`: with a tiers policy and `cross_provider: true`, `implemented-by: claude (sonnet, low), codex (gpt-6-astra, high)` and `reviewed-by: claude (sonnet, low)` passes the merge check with `strength: pass`. Reproduced at `edff61e` through `runMergeCheck` (exit 0). The same truncation makes `ateam review request` offer reviewers from the first group only.

## What Changes

1. `gateRuns` (`internal/review/gate.go`) reads the first group at the line start, as today, then every later `agent (…)` group on the line.
2. `reviewLines` takes the implementing agents from those groups, reports an agent named without a group, and under `cross_provider` rejects a reviewer equal to any of them.
3. `Implementers` gets the same reading, so `ateam review request` follows.
4. Tests: the #455 reproduction and its neighbours in `TestMergeCheckReview`, an `Implementers` case, and a fuzz property that every agent named on the line is a run or a finding.
5. `model-review` spec: ADDED *Every implementing run on the implemented-by line*.

## Scope & Non-Goals

- **In-bounds:** `internal/review/gate.go`, its tests, `internal/bootstrap/mergecheck_test.go`, `cmd/ateam/reviewlaunch_test.go`, the spec delta.
- **Non-goals:** the bot-author exemption (#456), quoted records (#457), the record's run against the line (#467), `gate-files.sh` coverage (#466); the dormant `ateam review check` path (#477; `record.go` already checks every implementer); allowing more than one `implemented-by:` line.

## Definition of Done

- The #455 body fails the merge check naming codex's run and the reused agent; each new branch is shown able to fail by a non-destructive mutation (`detection`).
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule; the owner's `gate-change-approved` on the final head.
