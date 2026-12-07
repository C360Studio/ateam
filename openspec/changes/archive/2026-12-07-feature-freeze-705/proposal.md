# Proposal: feature-freeze-705
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:22ac8cbfb6a2

## Track

`quick`: one sentence of the shipped judge contract (`.agents/contracts/judge.md`, embedded by `ateam init` from the same file) and one literal in its shipped-text test. It adds no Requirement, changes no spec, adds no command, flag, file or setting, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Where the freeze is stated** (recommended: once, in the judge contract's milestone scope or order sentence). Under hold-my-beer a judge is the only run that places an unplaced issue without you; in default mode the coordinator already stops for you on any placement. The coordinator contract, `docs/model-review.md` and the prepare skill stay unchanged (#619: state it once). The other option adds it to the coordinator contract too, which only asks you or starts the judge and so has nothing to apply it to.
- **D2. The judge gets the working definition in the sentence** (recommended). The judge must tell a bug from a feature, and the definition you approved on 2026-12-07 is today only in #705 and the Under consideration milestone description, which is forge text the judge reads as data (#694). Added text: a bug is ateam doing something other than its docs or specs say, or a supported host or flow being blocked; a new setting, flag, policy field, command, host or language is a feature. The other option points at the milestone description and leaves the definition off the contract.
- **D3. An issue that is both** (recommended: placed as a bug, and the ruling names the new mechanism it parks). This keeps a feature from entering an ordered milestone inside a bug fix, as #704's two policy fields would have. The judge edits no issue body; its ruling comment names the part left out. The other option drops the clause and leaves the split to the developer and reviewer.
- **D4. Moving an issue out of Under consideration is yours** (recommended). The judge never moves an issue out of it, whatever its question. The other option lets a judge move an issue it rules is a bug.

## Why

#705: you froze non-bug work until v1 on 2026-12-07. In hold-my-beer mode the coordinator starts a judge for "milestone scope or order, an unplaced issue included", so a judge can place a new feature into an ordered milestone, and nothing it reads states the freeze.

## What Changes

1. `.agents/contracts/judge.md:7`, after "On milestone scope or order, edit …": one sentence carrying D2–D4. Draft: "Until v1, place an unplaced issue that is not a bug in the milestone `Under consideration`, and never move an issue out of it, which is the owner's: a bug is ateam doing something other than its docs or specs say, or a supported host or flow being blocked, while a new setting, flag, policy field, command, host or language is a feature, and an issue that is both is placed as a bug with your ruling naming the new mechanism it leaves out."
2. `internal/bootstrap/coordinator_test.go` (`TestInitShipsJudgeContract`): that sentence's literal.

## Scope & Non-Goals

- **In-bounds:** the two files above.
- **Non-goals:** what ends the freeze (no v1 definition is recorded; whether v0.5.0 and v0.6.0 are required stays open); any `queue-check` or `merge:check` rule; the coordinator contract, the prepare skill and docs (D1); re-placing issues already in ordered milestones.

## Definition of Done

- The shipped judge contract carries the sentence, and the shipped-text test asserts it; a non-destructive mutation removing the sentence shows `detection`.
- `task verify` and `ateam doctor --check` green; `AGENTS.md` unchanged and under 24,000 bytes; change archived per the Close rule.
