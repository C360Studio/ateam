# Proposal: draft-ready-order-599
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:5f538009d1c3

## Track

`quick`: it adds no Requirement and changes no spec scenario, touches no capability under `openspec/specs/`, adds no exported surface (sentences of the shipped developer contract change; no command, flag, file or setting is added), and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. The developer marks a pull request ready only after its last push has reached it** (recommended). Before `gh pr ready`, the developer confirms the pull request's head is the commit it pushed and that a CI run is registered at that commit. Pushing and marking ready a second apart is what left semboids#36 with no `Required` at its head.
- **D2. The developer contract names the recovery for a ready head with only draft-skipped runs** (recommended). After marking ready, the developer looks at the CI runs at the head. When the run there finished with its jobs under their `(draft, skipped)` names and no queued, running or passing non-draft run at that head replaces it, the developer runs `gh pr ready <n> --undo` and then `gh pr ready <n>`, which starts a fresh run. Re-running the skipped run does not help: it reuses the draft payload and skips again. A required check that has simply not reported yet does not trigger this; the developer waits for the active run as today.
- **D3. No machine check and no workflow edit for now** (recommended). Alternatives, each a later issue if you want it: `ateam state pickup` reports a non-draft pull request whose head carries only draft-skipped runs (Go code and a forge query); or a comment beside `cancel-in-progress` in `ci.yml`, which is a gate file and would need your gate approval.

## Why

#599: on semboids#36 a run pushed and ran `gh pr ready` about a second apart. The run started by the ready mark carried the old head and was cancelled by the push's run, which carried the new head with `draft` still true, so every job skipped under its draft name. `gh pr checks --watch --required` then waited on a `Required` that was never going to report, about ten minutes of a session.

## What Changes

1. `.agents/contracts/developer.md` (copy: `developerContract` in `internal/bootstrap/review.go`), the ready-for-review paragraph: the ordering (D1) and the recovery (D2).
2. `.agents/protocol.md` § 2 step 4, the *CI on a draft is deferred* bullet: one sentence pointing at the ordering and the recovery.
3. Literals in `internal/bootstrap/coordinator_test.go`.

## Scope & Non-Goals

- **In-bounds:** the files above.
- **Non-goals:** the D3 alternatives; the `preflight` skill, which covers local gates, not CI; Gitea, where removing `WIP:` is an edit that reruns CI and the same ordering was not observed.

## Definition of Done

- Both copies of the developer contract carry the text and parity keeps them equal; the shipped-text test asserts the new sentence, and a non-destructive mutation removing it from `developerContract` shows `detection`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
