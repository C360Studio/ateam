# Proposal: quoted-record-457
Approved-by: Coby Leuschke (2026-11-28) sha256:e472aa991065

## Track

`design`: it touches a gate file (`internal/review/gate.go`) and adds a `model-review` Requirement. Detail and options: `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Quoted lines in a review record are not read as the record's own (D1).** Today a reviewer who follows the contract and quotes another reviewer's verdict as dissent makes the comment name two reviewers, so the merge check silently skips it and an earlier approval decides. After this change lines starting with `>` are a quotation: they never name the reviewer, the reviewed commit or the verdict, so the quoting record counts with its own verdict.
- **A later comment that tries to be a review record and fails is a finding (D2).** Today any comment that names the reviewer and a verdict but breaks the record rules is skipped without a word, so a rejection can vanish. After this change such a comment, later than the record the check uses, fails the check and says why, until the reviewer posts a record that parses. A person quoting an old record in a later comment trips it too; fencing the quote or a fresh record clears it.
- **The rule goes in a new spec Requirement rather than the long merge-gate one (D3).**

## Why

#457, from the whole-repository review at `review/whole/2026-11-28-7629666`: comments [codex `Verdict: APPROVE` at head; codex `Verdict: REQUEST CHANGES` at head quoting `> reviewed-by: gemini (…)` and `> Verdict: APPROVE`] pass the merge check, as does a later rejection quoting `> Head: <older PR commit>`. Reproduced at `b2db9a3` on both GitHub and Gitea (exit 0). It breaks the scenario *Rejecting record blocks*.

## What Changes

1. A record is read from its lines outside code fences and outside `>` quotations: agent, designated commit, verdict, model and effort (`internal/review/gate.go`, `recordcomment.go`). Pickup and `ateam review notify` read records with the same parser and follow.
2. `record` reports a later comment that names the reviewer on a `reviewed-by:` line (or the anonymous review heading) and has a `Verdict:` line, quoted or not, yet is not a record designating one pull request commit.
3. The reviewer contract (`internal/bootstrap/review.go`, `.agents/contracts/reviewer.md`) says quotations are ignored and a malformed later record fails the check.
4. Tests: the two #457 reproductions and their neighbours in `TestGateVerdict`, a fuzz property that appending quoted lines never changes a parsed record.
5. `model-review` spec: ADDED *Quoted dissent and malformed later records*.

## Scope & Non-Goals

- **In-bounds:** `internal/review/gate.go`, `internal/review/recordcomment.go`, their tests, the reviewer contract template and its generated copy, the spec delta.
- **Non-goals:** a later valid record by an agent other than the description's reviewer (#467 reads the record against the line); every-implementer reading (#455, PR #500) and the bot exemption (#456, PR #501), which this composes with; Markdown lazy continuation of a quote (an unmarked line counts, so it fails closed); file records (`aiprecord.go`), which keep reading quotes.

## Definition of Done

- Both #457 bodies fail the merge check on GitHub and Gitea; a record quoting dissent passes with its own verdict; each new branch `detection` under `task mutate:check`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule; the owner's `gate-change-approved` on the final head.
