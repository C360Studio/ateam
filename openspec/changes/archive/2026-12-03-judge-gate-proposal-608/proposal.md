# Proposal: judge-gate-proposal-608
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:c3b9df53677a

## Track

`quick`: it adds no Requirement and changes no spec scenario, touches no capability under `openspec/specs/`, adds no exported surface (sentences of the shipped developer, coordinator and judge contracts change; no command, flag, file or setting is added), and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. The developer says at proposal time whether the change will touch a gate file** (recommended). When a developer hands off at proposal approval, its handoff names each gate file its `tasks.md` says it will change, or says it will touch none. The gate-files script's own line is no help then, because the pull request holds only the proposal's documents.
- **D2. A proposal that will touch a gate file always waits for you, even under hold-my-beer** (recommended). The coordinator starts no judge for it, and treats a handoff that does not say either way the same. A judge started anyway answers "cannot decide" when the change's `tasks.md` names a gate file, so you rule instead. Every other proposal is still judged as today.
- **D3. No new machine check for now** (recommended). The text fix above is the whole change. Alternative: `spec:check` also fails a `Judged-by:` line on a change whose `tasks.md` names a gate file; that needs the gate-file list in Go as well as in the script, which #607 (PR #630) is reworking now, so it is better filed after #607 lands if you want it.

## Why

#608, from the 2026-12-03 whole-repository review: the coordinator contract already says a gate-file change stops for your proposal approval, but the only evidence it reads is the line `scripts/gate-files.sh <pr>` prints. At proposal time that line says `touches no gate file`, so the coordinator starts a judge and the `Judged-by:` line lifts the hold. The merge-time `Gate files` check still holds, so the gap is the proposal approval, not the merge.

## What Changes

1. `.agents/contracts/developer.md` (copy: `developerContract` in `internal/bootstrap/review.go`): the proposal handoff states the gate files the change will touch, read from `tasks.md`.
2. `.agents/contracts/coordinator.md` and `.agents/contracts/judge.md` (copies: `coordinatorContract`, `judgeContract` in `internal/bootstrap/templates.go`): no judge for such a proposal, or for one whose handoff does not say; a judge answers "cannot decide" when `tasks.md` names a gate file.
3. `docs/model-review.md` § Hold-my-beer: the proposal of a gate-file change stays the owner's.
4. Literals in `internal/bootstrap/coordinator_test.go`.

## Scope & Non-Goals

- **In-bounds:** the files above.
- **Non-goals:** the gate-file list itself (#607); a `spec:check` rule (D3); the merge-time `Gate files` check, which is unchanged.

## Definition of Done

- Both copies of each contract carry the text and parity keeps them equal; the shipped-text test asserts the new sentences, and a non-destructive mutation removing the coordinator's sentence from its template shows `detection`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
