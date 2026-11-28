# Tasks: implemented-by-agents-455

## 1. Approval

- [x] 1.1 Owner approves the proposal and design (`Approved-by: Coby Leuschke (2026-11-28) sha256:88067989c1a6`).

## 2. Implementation

- [ ] 2.1 `gateRuns` reads every group after the anchored first one (premise: anchored `gateRunsRe`, `internal/review/gate.go:836`, `:884-905`). Accept: `claude (sonnet, low), codex (gpt-6-astra, high)` gives two runs; a line with no group at its start gives none, as today.
- [ ] 2.2 `reviewLines` takes the implementing agents from the runs, reports an agent `gateAgents` names with no run, and under `cross_provider` rejects a reviewer equal to any implementing agent (premise: `implSingle` set only for one agent, `gate.go:563-574`, `:595`). Accept: the #455 body fails naming the reused agent and codex's stronger run; `claude (opus, high) with codex` fails naming codex; all three agents implementing fails saying no agent is left.
- [ ] 2.3 `Implementers` follows (premise: `gate.go:243`, consumed at `cmd/ateam/reviewlaunch.go:197`). Accept: a two-agent body excludes both providers from `eligible` under `cross_provider`.
- [ ] 2.4 Tests citing the ADDED Requirement: `TestMergeCheckReview` cases (`internal/bootstrap/mergecheck_test.go:532`), a `TestReviewRequest*` two-agent case, a `FuzzGateRuns` agents property; each new branch `detection` under `task mutate:check`.
- [ ] 2.5 Spec delta ADDED *Every implementing run on the implemented-by line* (`model-review`); `task verify`, `ateam doctor --check`, `ateam bench --selftest`.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so; ask the owner for `gate-change-approved` on the live head last.
