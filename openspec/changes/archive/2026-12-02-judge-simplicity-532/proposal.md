# Proposal: judge-simplicity-532
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:2dd445d65014

## Track

`quick`: it modifies one existing `harness` Requirement (*Judge approvals under the hold-my-beer opt-in*) and adds none, adds no exported surface (the judge contract `ateam init` ships already exists; one paragraph is added), and touches no boot path, durability/ack behavior or gate file.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. With Ponytail mode on, a judge asked about a design answers two questions: is it correct, and is it the simplest correct design.** This covers a proposal and its design awaiting approval, a design question, and a developer's question. For the second question the judge walks the Ponytail decision ladder for each decision and names every mechanism that no binding rule, owner ruling or accepted design requires, with replacement wording that removes it. Milestone, status-label and third-rejection rulings are unchanged.
- **D2. A correct design that is not the simplest is not approved.** The judge writes no `Judged-by:` line and answers No with the wording to cut; the developer applies it and a fresh judge rules, as any other No already flows today. "Cannot decide" stays for evidence that does not settle the question, not for a cut the judge can name.
- **D3. When earlier rulings on the same change argued a mechanism's details, the judge first asks whether that mechanism needs to exist**, before ruling on the details again.
- **D4. The judge learns the mode from `ateam state mode`** in its own checkout (on by default; the same value its session-start banner shows). With the mode off, the judge rules correctness only, as today.
- **D5. The judge contract points at the ladder in `AGENTS.md`, which its host already loads, rather than copying the six steps**, so the ladder keeps one copy. The coordinator's judge prompt does not change: the contract carries the question, so the hand-written workaround is no longer needed.

## Why

On semengine#826 (milestone v0.1.0-alpha.9) a cron-rules design ran eight judge rounds. Three design rounds each added mechanism to a durable NATS timer and each ended "cannot decide" on a correctness detail; no judge asked whether the timer was needed, though cron's log-only recovery policy made an in-process library enough. The owner asked "are we getting clever vs smart?" and the design was reversed. A fresh judge asked explicitly about simplicity cut one more piece in round 1 and approved in round 2.

## What Changes

1. Judge contract (repository copy and the `ateam init` template in `internal/bootstrap/templates.go`): one paragraph per D1–D5.
2. `harness` *Judge approvals under the hold-my-beer opt-in* modified: one sentence and one scenario for the shipped simplicity question.

## Scope & Non-Goals

- **In-bounds:** `.agents/contracts/judge.md`, `internal/bootstrap/templates.go`, `internal/bootstrap/coordinator_test.go`, the spec delta.
- **Non-goals:** the coordinator contract and `coordinate` skill (D5); the reviewer contract and its blocking bar (#523, PR #578); any tool that parses a ruling; a reviewer-side simplicity check.

## Definition of Done

- `TestInitShipsJudgeContract` asserts the paragraph's literals in the judge contract `ateam init` writes and keeps the repository copy equal; `task mutate:check` detects dropping the paragraph from the template.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived after the approving record.
