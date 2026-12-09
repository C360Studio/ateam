# Design: judge-round-cap-759

Drafted with the design skill in the developer run: claude, opus (`claude-opus-5-5`), medium effort.

## Context

- `.agents/contracts/coordinator.md:7` lists the owner gates; the only round limit is "a third `Verdict: REQUEST CHANGES` on one pull request", with three options, outside design read first. `:9` sends every gate it lists for a judge to a judge under hold-my-beer, and ends the run only when a judge answers "cannot decide".
- `.agents/skills/coordinate/SKILL.md:48` (Hold-my-beer judges) starts a judge per question and, after a design question, "a fresh judge for the approval"; nothing counts the judges a change has had. `:34` holds the architect launch the review limit uses.
- `.agents/contracts/judge.md:9` answers No while any unneeded mechanism remains, and asks first whether a mechanism needs to exist when earlier rulings argued its details; it has no view of how many rounds came before.
- `.agents/contracts/architect.md:9-11` *Round-limit read* starts only after a third `Verdict: REQUEST CHANGES` and reads "every rejecting record".
- `cmd/ateam/reviewlaunch.go` `roundsStop` enforces the review limit in code through `review-rounds-continue:`; no code reads `Ruling:` lines except the board's listing (`openspec/specs/harness/spec.md:2463`).
- `docs/daily-use.md:102-103`, `docs/model-review.md:160`, `docs/adr/0003-roles-and-routes.md:25` describe the gates and the architect's round-limit read.
- `internal/bootstrap/coordinator_test.go:149` `TestInitShipsRoundsContinueRule` pins the review-limit sentences in the shipped files; `internal/bootstrap/embedded.go:13` ships the root copies, so there is one source.
- #743 / PR #753 (issue #759 table): judges 1, 2 No; 3 approve; 4 No; 5 cannot decide; owner-requested consult; 6 No; 7 pending. Four owner prompts.

## Goals / Non-Goals

- Goals: the owner sees a change whose judge rounds are not converging before a fourth judge, with a way to send the design to a different model.
- Non-goals: a team setting for the number, an automatic consult (milestone v0.6.1 scope, owner 2026-12-09), code that counts rulings, any change to the review limit.

## Decisions

**D1. What counts, and where the limit sits (recommended: a).**
(a) A third judge ruling of No on one change, counting rulings on its proposal, its design questions and its developer's questions; approvals and "cannot decide" do not count, and rulings after a third rejected review belong to that limit. Fixed at three. Cost: one gate clause. On #743 it stops at judge 4, one round before the owner improvised the consult.
(b) Every judge ruling on the change. Cost: same text; stops changes that approved and then took one design question, which is normal flow.
(c) A number in `.agents/ateam.json`, validated by `ateam doctor --check` (the issue's proposal). Cost: setting, validator, docs, tests, under a feature freeze; no caller needs another number yet. Foreclosed by nothing in (a): a setting can replace the literal later.
Adopter seam: an adopter's coordinator stops one more kind of unit; doing nothing leaves the owner the same gate earlier.

**D2. Who answers at the limit (recommended: a).**
(a) The owner, always, hold-my-beer included. Cost: one owner prompt per stuck change. The question is whether the judges are converging; a judge answering it rules on its own series.
(b) A fresh judge, as the review limit does under hold-my-beer. Cost: none new, but #743's rounds 4-6 were judges; another judge would have kept the loop.

**D3. Options offered (recommended: a).**
(a) The review limit's three, in its order: outside design read (the architect's *Round-limit read*, reading the rulings instead of rejecting records), one more judge round, or cut the change to what the rulings accept with the rest as follow-up issues. Cost: architect paragraph grows a clause; reuses launch, digest and re-approval.
(b) Continue or stop only. Cost: less text; drops the option that ended #743's loop.

**D4. How "one more round" is recorded (recommended: a).**
(a) The owner's answer in the coordinator's session; it allows one judge, and the next No stops again. Cost: none; the coordinator already relays owner answers. Risk: a coordinator miscounting; the board lists rulings for the owner to check.
(b) A `judge-rounds-continue: <n>` line enforced in code like the review limit. Cost: parser, launch refusal, spec, tests; nothing launches judges through `ateam` to refuse.

## Risks / Trade-offs

- The count lives in the coordinator's reading of comments, not in code; a skipped count costs a round, not a merge, since judges never approve merges.
- A change with three honest Nos that were converging costs one owner prompt; "one more round" is the first answer it needs.

## Migration Plan

Text only. Adopters receive it on their next `ateam init` refresh; running coordinators pick it up at their next launch.

## Open Questions

None for the owner beyond D1-D5 in `proposal.md`.
