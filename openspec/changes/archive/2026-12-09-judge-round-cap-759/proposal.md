# Proposal: judge-round-cap-759
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:018c0639f4d1

## Track

`design`: the change edits contracts and a skill that `ateam init` ships to adopting repositories (exported surface, protocol § 2 Clarify trigger). See `design.md`. It touches no gate file.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Three judge refusals on one change stop for you** (D1). When a judge has answered No three times on the same change's proposal, design questions or developer questions, the coordinator starts no fourth judge and brings the change to you. Approvals and "cannot decide" answers do not count; the third rejected review keeps its own limit. The number is fixed at three, like the review limit, not a team setting.
- **You answer it, even in hold-my-beer mode** (D2). A judge is never asked whether its own rulings are converging: this stop always reaches you, with the rulings listed and their findings in one line each.
- **The same three ways out as the review limit** (D3). The coordinator offers, in this order: an outside design read by a read-only architect run on a different model, which writes its answer into the change's design for you to approve; one more judge round; or cutting the change down to what the rulings already accept, the rest filed as follow-up issues.
- **Your answer in the coordinator's session is the record** (D4). "One more round" allows exactly one more judge; its next No stops again. No new comment line or command counts judge rulings.
- **No automatic consult yet** (D5). Launching a consult by itself at the limit, and a team setting for the number, stay under consideration, as the milestone decided.

## Why

#759: on #743 (PR #753) a proposal took seven judge rounds and four owner prompts; each round found something real, and the design converged only when the owner asked for an outside consult, which showed the design was over-built. Review rounds already stop at the third rejection (#639); judge rounds have no limit.

## What Changes

1. `.agents/contracts/coordinator.md`, `.agents/skills/coordinate/SKILL.md`: the new owner gate, its count, its three options.
2. `.agents/contracts/architect.md`: the round-limit read also follows a judge limit, reading the rulings.
3. `docs/daily-use.md`, `docs/model-review.md`, `docs/adr/0003-roles-and-routes.md`: one clause each.
4. `harness` Requirement *Judge approvals under the hold-my-beer opt-in*: one scenario pinning the shipped text; a bootstrap test pins it.

## Scope & Non-Goals

- **In-bounds:** the files above, their bootstrap test, this change's spec delta.
- **Non-goals:** an `.agents/ateam.json` setting for the number; an automatic consult; a `judge-rounds-continue:` line or code that counts rulings; changing the review limit; the judge contract.

## Definition of Done

- A bootstrap test pins the shipped sentences; a non-destructive mutation removing the coordinator's gate gives `detection`.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
