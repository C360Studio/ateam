# Proposal: record-run-467
Approved-by: Coby Leuschke (2026-11-28) sha256:48738293fd45

## Track

`design`: it touches a gate file (`internal/review/gate.go`) and adds a `model-review` Requirement. Detail and options: `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Claude's `/review-pr` adapter counts as code (D1).** Today a docs-only pull request, or a docs-only commit after an approving record, can rewrite `.claude/skills/review-pr/SKILL.md`, the file Claude loads for `/review-pr`, with no review; its `.agents/` and `.gemini/` twins already count as code. After this change it is code too, so an edit to it needs a review record.
- **The review record must name the run the description names (D2).** Today strength is read only from the description's `reviewed-by:` line, and the record is matched by agent alone: a record by `codex (gpt-5.4, low)` passes under a line claiming `codex (gpt-6-astra, high)`. After this change the latest record's `reviewed-by:` run must equal the description's (model and effort), or the merge check fails naming both.
- **A record with no `reviewed-by:` run stops clearing the gate (D3).** Today a record may be only an `### Independent Cross-Agent Review` heading. After this change it fails the check, because it names no run to compare; none of the last 150 merged pull requests used that form.
- **The rule goes in a new `model-review` Requirement (D4)**, not the long merge-gate one that #466 is about to edit.

## Why

#467, from the whole-repository review at `review/whole/2026-11-28-7629666`: (1) `gateIsDoc` (`internal/review/gate.go:768`) treats `.claude/skills/review-pr/SKILL.md` as a document; (2) the record is matched by agent only (`:684`), reproduced as exit 0 and `strength: pass` with description `codex (gpt-6-astra, high)` and record `codex (gpt-5.4, low)`.

## What Changes

1. `gateIsDoc` and its copy `statusIsDoc` (`internal/state/commitstatus.go:648`) exclude `.claude/skills/review-pr/`; the code-PR wording in `.agents/protocol.md` § 4, `.agents/rules-index.md` and their generator rows (`internal/bootstrap/templates.go:714,716`) names it.
2. `record` compares the chosen record's run (`ParseRecordComment`) with the description's `reviewed-by:` run and reports a mismatch or a missing run.
3. The reviewer contract record section (`internal/bootstrap/review.go:61`, `.agents/contracts/reviewer.md`) says the record's line must match the description's and drops the heading-only form.
4. Tests on both forges in `internal/review/gate_test.go` and `internal/state` for the classification.
5. `model-review` spec: ADDED *Review record run and the Claude review-pr adapter*.

## Scope & Non-Goals

- **In-bounds:** the files above, their tests, the spec delta.
- **Non-goals:** a later valid record by an agent other than the description's reviewer (dissent is quoted and answered under the reviewer contract; unchanged); #455, #456, #457, #466, which this composes with; the dormant `ateam review check` path; `ParseRecordComment`'s acceptance of the heading form for pickup and notify.

## Definition of Done

- Both #467 reproductions fail the merge check on GitHub and Gitea; a matching record passes; each new branch `detection` under `task mutate:check`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule; the owner's `gate-change-approved` on the final head.
