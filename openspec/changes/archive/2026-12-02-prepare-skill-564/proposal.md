# Proposal: prepare-skill-564
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:58f2f325b6f7

## Track

`design`: it adds a spec Requirement (*Prepare skill*) and exported surface reachable from an adopting repository (`ateam init` writes an eighth canonical skill and doctor checks it). It touches one capability (`harness`) and no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Every repository `ateam init` sets up gets the new skill** (recommended). It sits unused until someone runs it, and the parity check treats it like the other seven. The other option keeps it in this repository only, where adopters, who need it most, never see it.
- **You see the whole draft in your session and answer once; nothing reaches the forge before your yes** (recommended). The draft lists every milestone, issue, order, dependency and label change it will make. The other option posts the draft to the forge first so it outlives the session, at the cost of a new artifact to clean up.
- **After your yes, each existing issue it moves gets a dated owner-decision comment, and each milestone it writes says it was written on your approval** (recommended). That is the form you already use, and pickup's decision list shows it. The other option records it only on the milestone, so moved issues show no decision.
- **It is tried once, end to end, on a throwaway repository before merge** (recommended): a first milestone from nothing, then a second one after it. You delete that repository afterwards. The other option tests only the shipped text and leaves the end-to-end check to its first real use.

## Why

#564. `/coordinate` stops unless a milestone has an `Order:` line (and `After:` when it follows another), every open issue is placed, `Depends on:` lines are in place and `status:` labels are current. Nothing helps a user get there; #543 was that gap showing up as a bug.

## What Changes

1. New canonical skill `.agents/skills/prepare/SKILL.md` with adapters `.claude/skills/prepare/SKILL.md` and `.gemini/commands/prepare.toml`: read the repository and forge, ask only what it cannot read (two to four choices, one recommended), draft one plan, write it on the owner's yes with `gh` or `tea`, then check it with `ateam state queue-check` and `ateam state next --milestone`.
2. `internal/bootstrap`: `prepare` joins `canonicalSkills`, its template and doctor markers.
3. `docs/daily-use.md` § 7 names `prepare` as the step before `/coordinate`; the skill counts in README, `docs/adoption.md`, `docs/brownfield.md` and `.agents/README.md` go from seven to eight.

## Scope & Non-Goals

- **In-bounds:** the files above, an init test, this change's spec delta.
- **Non-goals:** a new `ateam` subcommand; any edit to the coordinate skill or the coordinator and judge contracts; a judge path of its own (under hold-my-beer, what `prepare` leaves undecided still reaches the judge through the coordinator's existing scope-and-order gate); fixing `main` CI, labels or host manifests it finds missing (it reports them).

## Definition of Done

- In the throwaway repository, for each prepared milestone `ateam state queue-check` reports no finding naming it or its issues, and `ateam state next --milestone '<title>'` names an issue.
- An init test finds the skill and both adapters; a mutation dropping `prepare` from the canonical list shows `detection`.
- `ateam doctor --check`, `task verify` and `ateam bench --selftest` green; change archived per the Close rule.
