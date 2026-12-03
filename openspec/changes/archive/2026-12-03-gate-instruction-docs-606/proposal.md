# Proposal: gate-instruction-docs-606
Approved-by: Coby Leuschke (2026-12-03) sha256:f0837fcaf9a4

## Track

`design`: it changes `internal/review/gate.go`, a gate file (protocol § 4 *Gate files*), touches two capabilities (`model-review`, `harness`) and changes what an adopting repository's merge gate requires. It needs the owner's `gate-change-approved` before it can merge.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A pull request that edits the agents' instructions needs an independent review, as one editing code does** (recommended; cost accepted 2026-12-03). The instructions are `AGENTS.md` and `CLAUDE.md` wherever they sit in the tree, the shared protocol, the rules index, and every skill and its Claude adapter. Today a pull request touching only those files merges with no review, and a commit to them after the approving review keeps the old approval, so the reviewer's own blocking bar and the gate-approval steps can change unread. After this, every edit to them carries `implemented-by:` and `reviewed-by:` lines, and a later edit needs a new review. The other option, covering only the files the issue names at the repository root, leaves a nested `AGENTS.md` that Codex and Gemini load, or a `CLAUDE.md` that Claude loads, unreviewed.
- **The design notes, the docs folder, the adapters guide and the OpenSpec files stay documents.** They are not loaded as instructions; the proposal-approval and gate-file approvals already guard the OpenSpec ones.
- **One rule decides "document" for both the merge check and the review-record status ateam posts** (recommended). Today the status keeps its own copy of the rule, which would keep treating these files as documents and show a stale review as current. The other option, editing both copies and adding a test that they agree, keeps two places to forget next time.
- **An adopting repository gets the stricter rule when it upgrades ateam.** Doing nothing there means a pull request that edits only its `AGENTS.md` or a skill waits for a review it did not need before.

## Why

#606, from the whole-repository review `review/whole/2026-12-03-17fb68e`: `gateIsDoc` (`internal/review/gate.go:842-847`) calls every `.md` a document except four directories, so `AGENTS.md`, `.agents/protocol.md`, `.agents/rules-index.md` and every skill but `review-pr` skip the review the reviewer's contract (`.agents/contracts/reviewer.md:3`) depends on. Third instance of the #325 / #467 invariant: the reviewer's instructions need a review.

## What Changes

1. `internal/review`: one exported classifier names the instruction family as code; `internal/state/commitstatus.go` calls it and its copy goes.
2. Protocol § 4, the merge-check rule row (repository and `ateam init` templates) and `docs/model-review.md` list the family.
3. `model-review` *Review record run and the Claude review-pr adapter* and `harness` *Merge gate and CI workflow enforcement* say so.

## Scope & Non-Goals

- **In-bounds:** `internal/review/gate.go`, `internal/state/commitstatus.go`, their tests, `internal/bootstrap/templates.go`, `.agents/protocol.md`, `.agents/rules-index.md`, `docs/model-review.md`, this change's spec deltas.
- **Non-goals:** the gate-file list (#607), the default-branch base (#604/#603), draft findings (#605), event-head binding (#593), and the dormant `ateam review check` path, which has no classifier.

## Definition of Done

- A table test over the whole family and its non-members; `task mutate:check` gives `detection` with any one exclusion dropped.
- Spec scenarios updated; `task verify`, `ateam doctor --check` and `ateam bench --selftest` green; the owner's gate approval last.
