# Tasks: implemented-by-agents-455

## 1. Approval

- [x] 1.1 Owner approves the proposal and design (`Approved-by: Coby Leuschke (2026-11-28) sha256:88067989c1a6`).

## 2. Implementation

- [x] 2.1 `gateRuns` reads every group after the anchored first one (premise: anchored `gateRunsRe`, `internal/review/gate.go:836`, `:884-905`). Accept: `claude (sonnet, low), codex (gpt-6-astra, high)` gives two runs; a line with no group at its start gives none, as today.
- [x] 2.2 `reviewLines` takes the implementing agents from the runs, reports an agent `gateAgents` names with no run, and under `cross_provider` rejects a reviewer equal to any implementing agent (premise: `implSingle` set only for one agent, `gate.go:563-574`, `:595`). Accept: the #455 body fails naming the reused agent and codex's stronger run; `claude (opus, high) with codex` fails naming codex; all three agents implementing fails saying no agent is left.
- [x] 2.3 `Implementers` follows (premise: `gate.go:243`, consumed at `cmd/ateam/reviewlaunch.go:197`). Accept: a two-agent body excludes both providers from `eligible` under `cross_provider`.
- [x] 2.4 Tests citing the ADDED Requirement: `TestMergeCheckReview` cases (`internal/bootstrap/mergecheck_test.go:532`), `TestReviewRequest` two-agent body cases, the in-process `TestGateEveryImplementingAgent` and a `FuzzGateGroups` agents property (`internal/review/gate_test.go`); each new branch `detection` under `task mutate:check` (the merge-check script runs a subprocess, so mutation runs against the in-process tests).
- [x] 2.5 Spec delta ADDED *Every implementing run on the implemented-by line* (`model-review`); `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 2R. Review round 1 (REQUEST CHANGES at 78b1646)

- [x] 2R.1 P1: an empty, blank or comma-only later group (`codex ()`, `codex ( , )`) counted its agent as grouped yet gave no run, so `Implementers` dropped codex and the gate passed strength (premise: `gateGroupAgents` counts every group, `gateGroupRuns` returns none for it, `internal/review/gate.go` `gateUngrouped`). Accept: `gateUngrouped` reports an agent with a group holding no model, in the gate and `Implementers`; literal regressions in `TestGateEveryImplementingAgent` (cross off strength, cross on), `TestReviewRequest` (no eligibility, exit 2) and `TestMergeCheckReview`; `FuzzGateGroups` asserts every named agent has a run or is reported; the refusal mutant is `detection` in all three.

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so; ask the owner for `gate-change-approved` on the live head last.
