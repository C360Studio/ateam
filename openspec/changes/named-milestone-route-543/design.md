# Design: named-milestone-route-543

## Context

Opened at `24ea536`, re-read after merging `main` at `e9b15dd` (#560, #562, #561 landed):

- `cmd/ateam/main.go:155-156` dispatches `next` as `runStateNext(repoRoot)` without `args[1:]`, so every argument (`-milestone x`, `--help`) is dropped and the default result prints with exit 0. `:515-531` `runStateNext` exits 1 only for `NextNotSynced`. `:178-185` `stateUsage` lists `next` with no flags. Siblings parse with `flag.NewFlagSet(..., flag.ContinueOnError)` (`:260` pickup, `:279` writer, `:294` prune).
- `internal/state/next.go:113-210` `computeNext`: builds `orders` per milestone title from the lowest-numbered card's description (`:131-138`), lists `NoOrder` (`:150-157`), then `earliestMilestone` (`:214-247`) picks the one root among milestones with an open ordered issue, or returns `NextAmbiguous`/`NextCycle`/`NextNoOrdered`. The walk (`:174-208`) applies the skip rules to `orders[res.Milestone]`.
- `internal/state/forge.go:872-873` caches only a milestone's title and description on each card; no number is kept, and milestones are known only through their open issues' cards.
- `.agents/skills/coordinate/SKILL.md:14` (= `internal/bootstrap/templates.go:409`) step 1, as #541 rewrote it: sync, `next`, queue-check, read every in-flight unit's handoff, then "Stop the run with a handoff when `main` is red or `next` names nothing"; no step for a named milestone.
- `.agents/contracts/coordinator.md:7` (= `templates.go:370`): "Stop the whole run when `main` CI is red or `ateam state next` names nothing." The same rule as step 1, so a scoped `none` would get both a stop and a route.
- `.agents/contracts/judge.md:3` (= `templates.go:380`): the prompt names the compare output "showing you are not weaker than every run you rule on"; "If the prompt lacks the compare output, say so". `:7` (= `templates.go:384`): ruling comment holds "the compare output"; on milestone order the judge edits `Order:`. Nothing mentions `After:`. `:5`: answer only the question, from its evidence; "cannot decide" is valid.
- `.agents/contracts/coordinator.md:9`: compare runs "for each run it rules on"; with none, it runs nothing.
- `openspec/specs/harness/spec.md` *Shared computed next issue* and *Optional coordinator role* (now carrying #557's and #541's scenarios).
- Tests: `internal/state/next_test.go:134` `TestComputeNextReasons` (table), `internal/bootstrap/coordinator_test.go:74` `TestInitShipsJudgeContract`, `:386` `TestInitShipsHerdrCoordinatorLaunches` (#541), #557's required-check wait assertions (`:164`).
- #543 comments: (1) an `Order:` with no `After:` left two roots; (2) the root cause was a stale `After:` title; (3) the judge's ruling had no compare to quote; (4) an archived change kept an unticked task; (5) gate-PR-last conflicts with head-pinned approval.

## Goals / Non-Goals

**Goals:** a coordinator can ask `next` about the milestone the owner named; a mistyped flag fails; a missing order on that milestone becomes a gate; a judge's order ruling needs no compare and never leaves `next` ambiguous silently.

**Non-goals:** comments 2, 4, 5 (proposed as split issues); milestone numbers; other subcommands' arguments; anything #541 already shipped (step-1 handoff reconciliation, hc launches, wake-up delivery, digest-bound relays, gate-approval routing), which this change keeps as is.

## Decisions

**D1. Scope `next` to a milestone.** (a) *Recommended:* `ateam state next --milestone <title>`: case-insensitive exact title match. The walk runs on that milestone's `Order:` with the existing skip rules, skipping `earliestMilestone`, so `After:` and global ambiguity do not apply. A matched milestone with no `Order:` yields `none (milestone has no order)`; no cached open issue in that title yields `none (no open issue in milestone)`. `Unplaced` and `NoOrder` print as today. Exit 0 for both (a result, like today's `none`). Cost: ~20 lines in `computeNext` plus a parameter; blast radius `next` only (pickup passes no milestone). (b) The skill reads the description through `gh api`/Gitea API itself: no CLI change, but the coordinator re-implements `Order:` parsing and the claimed/blocked/depends skip rules in prose, per forge. (c) Also accept the milestone number: needs a new cached field filled by both forge syncs; forecloses nothing in (a) and can follow. *Adopter seam:* a new optional flag; without it `next` is unchanged.

**D2. Unknown arguments.** (a) *Recommended:* parse with `flag.NewFlagSet("state next", flag.ContinueOnError)`; a parse error or a positional argument exits 2 with the usage on stderr; `-h`/`--help` prints usage and exits 0. Exit 2 keeps 1 meaning "not synced" (`main.go:512`). (b) Exit 1 like pickup/prune: conflates a typo with a missing sync. *Adopter seam:* a script passing stray arguments to `next` now fails; none in this repo does (`git grep 'state next '`).

**D3. A named milestone without an order.** (a) *Recommended:* the same narrow exception in coordinate step 1 and in `coordinator.md:7`, plus both templates: when the owner named a milestone, step 1 runs `ateam state next --milestone '<title>'` in place of `ateam state next`; a `milestone has no order` result is a milestone-order gate (step 4, or a judge under Hold-my-beer Mode), which takes precedence over "stop when `next` names nothing"; every other `none` reason still stops the run; the coordinator never coordinates another milestone's issue in its place. #541's step-1 handoff reconciliation stays. (b) Only step 1: the contract's unchanged stop rule contradicts it (judge ruling on PR #563). (c) Stop and report: costs the owner a second start. *Adopter seam:* contract and skill text only.

**D4. Compare for a ruling on no run.** (a) *Recommended:* `judge.md:3` gains: when the question rules on no implementing run, as a milestone scope or order question does, write `Compare: not applicable (no run ruled on)` in the ruling instead of saying the output is missing; the last paragraph's own-run record stands. A proposal or review ruling always rules on a run and keeps its compare. (b) Compare the judge against the coordinator run: ranks a run the judge does not rule on, meaningless. *Adopter seam:* contract text only.

**D5. Order health after an order edit, bounded by the question.** (a) *Recommended:* `judge.md:7` gains: after an `Order:` edit, run `ateam state sync`; only when it succeeds, run `ateam state next`. When it reports the order ambiguous or a cycle, edit an `After:` line only where the question and its evidence establish that precedence, then sync and run `next` again, quoting each old and new line. When they do not establish it, leave `After:` unchanged and name the ambiguity in the ruling as a separate ordering question, answered "cannot decide". With roots A and B, `A After: B` and `B After: A` both give one root but opposite priorities, so making `next` succeed is no authority to pick one. (b) Edit `After:` until one milestone is first: unbounded; can reorder milestones nobody asked about. (c) Leave it to the queue-check split: catches a dangling `After:` later, not the ambiguity the edit causes now. *Adopter seam:* contract text only.

**D6. Spec placement.** (a) *Recommended:* two new Requirements, *Milestone-scoped next issue* (D1, D2) and *Named milestone routing in coordinate and judge* (D3–D5). *Shared computed next issue* stays untouched (it sits at the 500-character warning limit), and *Optional coordinator role*, now carrying #557's and #541's scenarios, is not restated, so none of them can be dropped by a stale copy. (b) Modify those two Requirements: each MODIFIED block must restate every current scenario.

## Risks / Trade-offs

- #541 rewrote step 1 too: this edit appends to that paragraph and must keep its handoff reconciliation; `TestInitShipsHerdrCoordinatorLaunches` and #557's wait assertions stay as they are, and the new test is a separate function.
- A title match is exact: `v0.4.12` alone does not match `v0.4.12 herdr app / host fixes`; the coordinator copies the title from `next`'s `no order:` line or the forge.
- D5 can end an order ruling with `next` still ambiguous; that is surfaced to the owner rather than resolved by guess.

## Migration Plan

One PR; nothing migrates.

## Open Questions

None beyond D1–D6; each carries a recommended option ruled through the proposal approval.
