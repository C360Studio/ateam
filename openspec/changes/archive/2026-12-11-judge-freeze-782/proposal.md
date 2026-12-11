# Proposal: judge-freeze-782
Approved-by: cglusky (2026-12-11) sha256:8ca5f903b398

## Track

`quick`: no design trigger applies. The change moves one sentence from the shipped judge contract into ateam's own root `AGENTS.md` (one § 3 row, mirrored in `.agents/rules-index.md`) and changes one shipped-text test. It adds no Requirement (no spec states the freeze), no command, flag, file or setting, removes rather than adds shipped surface, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Where ateam's freeze lives: a § 3 row in ateam's root `AGENTS.md`, mirrored in `.agents/rules-index.md`** (recommended). Every run in this repository loads it, the judge included (its contract opens "`AGENTS.md` is loaded by your host"), and `ateam init` never ships it: adopters get the `defaultAgentsMD` template from `internal/bootstrap/templates.go`, not this file. Alternatives: `.agents/protocol.md` (also ateam's own copy, but long and read in sections, so a judge may miss it); a review-policy field (a new policy field, which the freeze itself forbids); the `Under consideration` milestone description (forge text a judge reads as data, #694, rejected in feature-freeze-705 D2).
- **D2. The rule keeps its current reach: it binds a judge placing an issue, word for word as #705 approved it** (recommended). The other option widens it to every run that places an issue (prepare, coordinator), which today stop for your yes on any placement anyway.
- **D3. The shipped judge contract keeps no placement policy at all** (recommended). A judge already follows its repository's `AGENTS.md`, so a pointer sentence ("follow any placement rule your `AGENTS.md` states") adds nothing. The other option ships that pointer.
- **D4. A test guards both sides** (recommended): a fresh `ateam init` writes no file containing `Under consideration`, and ateam's root `AGENTS.md` carries the moved rule. This also answers #782's unchecked question for every shipped file, not only the judge contract. The other option only drops the old literal.

## Why

#782: #705 put ateam's own feature freeze into `.agents/contracts/judge.md`, which `ateam init` ships byte for byte (#619). In an adopting repository under hold-my-beer the judge is told to use a milestone that repository lacks, and to classify its issues by whether ateam misbehaves. Adopters cannot edit the sentence out without failing their template-pin check (C360Studio/semengine#936).

## What Changes

1. `.agents/contracts/judge.md:7`: delete the sentence starting "Until v1, place an unplaced issue …".
2. `AGENTS.md` § 3 and `.agents/rules-index.md` § 3: one `review` row. Draft: "Until v1 (#705), a judge placing an unplaced issue that is not a bug puts it in the milestone `Under consideration`, and never moves an issue out of it, which is the owner's: a bug is ateam doing something other than its docs or specs say, or a supported host or flow being blocked, while a new setting, flag, policy field, command, host or language is a feature, and an issue that is both is placed as a bug with the ruling naming the new mechanism it leaves out."
3. `internal/bootstrap/coordinator_test.go`: drop the literal from `TestInitShipsJudgeContract`; add the D4 test.

## Scope & Non-Goals

- **In-bounds:** the four files above and this change.
- **Non-goals:** what ends the freeze; any other shipped policy text (the D4 test finds none naming the milestone); re-placing issues; the coordinator contract and prepare skill (D2).

## Definition of Done

- The D4 test passes; mutations restoring the sentence to the judge contract, or deleting the `AGENTS.md` row, each show `detection`.
- `task verify` and `ateam doctor --check` green; `AGENTS.md` under 24,000 bytes; change archived per the Close rule.
