# Proposal: protocol-reference-619
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:c2eef6c77fe0

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Only this repository's `.agents/protocol.md` gets shorter; the protocol `ateam init` writes for adopters keeps its full text** (recommended). Developers and reviewers here read about 6 KB less per pull request. Adopters lose nothing, because their copy still holds every detail, and open PR #670's template edits are not touched. The other option also shortens the shipped protocol, which needs a docs home that ships into adopters' repositories.
- **D2. Four reference passages move to the docs, and each keeps its binding sentence and a link in the protocol** (recommended):
  - the adoption-scope detail goes to the adoption guide's language boundaries;
  - the test-to-spec syntax, scanner rules and language limits go to a new `docs/test-attribution.md`;
  - the gate-files check's CI history goes to the adoption guide's merge-gate section;
  - the dormant configured-route explanation (evidence binding, exceptions, trusted policy and attestation limits) goes to `docs/model-review.md`. The protocol keeps the route duties: validate the route before implementation, revalidate against every actual implementation model after an escalation, follow the model-review procedure, and require an outranking reviewer and an owner exception at the ceiling.

  The protocol still says to run and keep test attribution, that attribution does not prove semantic coverage, and that the reference must be read when adding or moving tests. It also keeps the live gate and the owner's gate-file approval. Section headings stay, so the developer, reviewer and preflight read instructions still resolve. The other option moves only the test-to-spec passage.
- **D3. The check that the `__pycache__` scanner note stays quoted follows the sentence into the adoption guide** (recommended). The check keeps reading it in the shipped protocol too. The other option keeps that one sentence in the protocol.

## Why

#619, option 3 as the owner decided on 2026-12-06 (issue comment 7462923089): move reference material to docs, keeping the binding sentence and the link. The judge's scope ruling requires live-gate and owner authority to stay visible, and configured routes to stay documented for adopters.

## What Changes

1. `.agents/protocol.md`: the four passages are replaced by their binding sentences and links (wording in `tasks.md` 2.1).
2. `docs/test-attribution.md` (new) holds the test-to-spec passage word for word. The adoption guide and `docs/model-review.md` gain only the sentences they do not already state. `README.md`'s docs table lists the new file.
3. `internal/bootstrap/wording_test.go`: the `__pycache__` check reads the repository's adoption guide instead of its protocol (D3).

## Scope & Non-Goals

- **In-bounds:** the files above.
- **Non-goals:** the shipped protocol, the contracts and `templates.go` (D1); `ateam test-spec` and every other check; the rest of the protocol, including the Close step that #670 edits; option 4 of #619.

## Track

`quick`: it changes no spec Requirement, capability, exported surface, boot path, durability or ack behaviour, or gate file.

## Definition of Done

- Every sentence removed from the protocol appears in its docs target, or is restated by a sentence the protocol keeps. This is checked word for word in `tasks.md` 2.2.
- Byte counts before and after for the protocol and each docs target, plus each role's required reads.
- `task verify` and `ateam doctor --check` green.
