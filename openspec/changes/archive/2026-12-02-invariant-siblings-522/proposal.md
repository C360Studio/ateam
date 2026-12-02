# Proposal: invariant-siblings-522
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:a02178155474

## Track

`design`: adds a `model-review` Requirement and changes the developer and reviewer contracts that `ateam init` ships to adopting repositories. It touches no gate file and no Go behaviour beyond the two contract templates.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. After a rejecting review, the author posts an invariant note before asking for the next round.** For each blocking finding it names the rule the code broke, every other place that must keep that rule (callers, sibling handlers, entry points) with what was checked there, and the test covering each place. It is one pull request comment in plain prose, with no fixed format a tool parses.
- **D2. A reviewer who finds one instance of a wider problem says so in the record.** The record names the rule that broke and which sibling places the reviewer did and did not check, so the first rejection scopes the whole fix instead of one path.
- **D3. The next round checks the note.** The reviewer confirms each finding closed on every place the note lists; a sibling place the note left out and the reviewer finds broken counts as the same finding still open, not a new one.
- **D4. No tool warning for a missing note in this change.** The optional warning from `ateam review request` is left out; it would need a marker line every adopter learns, because any plain comment check is satisfied by the handoff comment `ateam state handoff` already posts. (Decided A by judge-522 on PR #576, 2026-12-02; the issue offered it as optional.)

## Why

On semsource#483 and #488 (2026-11-30) each pull request took three rejecting rounds, each a real bug on a sibling path of the same broken rule. The round-1 record already described the class, but the author's fix and the reviewer's request both named one path, so the third-round stop from #411 fired on pull requests that were never bikeshedding.

## What Changes

1. Developer contract (repository copy and `ateam init` template): the invariant note after `REQUEST CHANGES`.
2. Reviewer contract (both copies): name the invariant and sibling paths checked and unchecked; from round two, check findings closed on every path the note lists.
3. `AGENTS.md` and `.agents/rules-index.md`: the reviewer row gains both clauses.
4. One ADDED `model-review` Requirement.

## Scope & Non-Goals

- **In-bounds:** `.agents/contracts/{developer,reviewer}.md`, `internal/bootstrap/review.go`, `AGENTS.md`, `.agents/rules-index.md`, a bootstrap test, the change's spec delta.
- **Non-goals:** the blocking bar and the round cap (issue § Not asked); #523's bar change; the re-review message text; any gate file; a record or note grammar.

## Definition of Done

- A bootstrap test asserts the new developer and reviewer sentences in the generated contracts; `TestCanonicalReviewContracts` keeps the repository copies equal; `task mutate:check` detects removing each.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived after the approving record.
