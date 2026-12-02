# Design: named-milestone-route-543

## Context

Opened in this run at `24ea536`:

- `cmd/ateam/main.go:155-156` dispatches `next` as `runStateNext(repoRoot)` without `args[1:]`, so every argument (`-milestone x`, `--help`) is dropped and the default result prints with exit 0. `:512-528` `runStateNext` exits 1 only for `NextNotSynced`. `:178-185` `stateUsage` lists `next` with no flags. Siblings parse with `flag.NewFlagSet(..., flag.ContinueOnError)` (`:260` pickup, `:279` writer, `:294` prune).
- `internal/state/next.go:113-210` `computeNext`: builds `orders` per milestone title from the lowest-numbered card's description (`:131-138`), lists `NoOrder` (`:150-157`), then `earliestMilestone` (`:214-247`) picks the one root among milestones with an open ordered issue, or returns `NextAmbiguous`/`NextCycle`/`NextNoOrdered`. The walk (`:174-208`) applies the skip rules to `orders[res.Milestone]`.
- `internal/state/forge.go:872-873` caches only a milestone's title and description on each card; no number is kept, and milestones are known only through their open issues' cards.
- `.agents/skills/coordinate/SKILL.md:14` (= `internal/bootstrap/templates.go:409`) step 1: stop when `next` names nothing; no step for a named milestone.
- `.agents/contracts/judge.md:3` (= `templates.go:380`): the prompt names the compare output "showing you are not weaker than every run you rule on"; "If the prompt lacks the compare output, say so". `:7` (= `templates.go:384`): ruling comment holds "the compare output"; on milestone order the judge edits `Order:`. Nothing mentions `After:`.
- `.agents/contracts/coordinator.md:9`: compare runs "for each run it rules on"; with none, it runs nothing.
- `openspec/specs/harness/spec.md:1408-1430` *Shared computed next issue*; `:1470` *Optional coordinator role*, modified by both PR #560 (#557) and PR #562 (#541).
- Tests: `internal/state/next_test.go:134` `TestComputeNextReasons` (table), `internal/bootstrap/coordinator_test.go:74` `TestInitShipsJudgeContract`.
- #543 comments: (1) an `Order:` with no `After:` left two roots; (2) the root cause was a stale `After:` title; (3) the judge's ruling had no compare to quote; (4) an archived change kept an unticked task; (5) gate-PR-last conflicts with head-pinned approval.

## Goals / Non-Goals

**Goals:** a coordinator can ask `next` about the milestone the owner named; a mistyped flag fails; a missing order on that milestone becomes a gate; a judge's order ruling needs no compare and leaves one first milestone.

**Non-goals:** comments 2, 4, 5 (proposed as split issues); milestone numbers; other subcommands' arguments; coordinator contract text.

## Decisions

**D1. Scope `next` to a milestone.** (a) *Recommended:* `ateam state next --milestone <title>`: case-insensitive exact title match. The walk runs on that milestone's `Order:` with the existing skip rules, skipping `earliestMilestone`, so `After:` and global ambiguity do not apply. A matched milestone with no `Order:` yields `none (milestone has no order)`; no cached open issue in that title yields `none (no open issue in milestone)`. `Unplaced` and `NoOrder` print as today. Exit 0 for both (a result, like today's `none`). Cost: ~20 lines in `computeNext` plus a parameter; blast radius `next` only (pickup passes no milestone). (b) The skill reads the description through `gh api`/Gitea API itself: no CLI change, but the coordinator re-implements `Order:` parsing and the claimed/blocked/depends skip rules in prose, per forge. (c) Also accept the milestone number: needs a new cached field filled by both forge syncs; forecloses nothing in (a) and can follow. *Adopter seam:* a new optional flag; without it `next` is unchanged.

**D2. Unknown arguments.** (a) *Recommended:* parse with `flag.NewFlagSet("state next", flag.ContinueOnError)`; a parse error or a positional argument exits 2 with the usage on stderr; `-h`/`--help` prints usage and exits 0. Exit 2 keeps 1 meaning "not synced" (`main.go:512`). (b) Exit 1 like pickup/prune: conflates a typo with a missing sync. *Adopter seam:* a script passing stray arguments to `next` now fails; none in this repo does (`git grep 'state next '`).

**D3. Coordinate step 1 for a named milestone.** (a) *Recommended:* one sentence in step 1: when the owner named a milestone, run `ateam state next --milestone '<title>'` in place of `ateam state next`; `milestone has no order` is a milestone-order gate (step 4, or a judge under Hold-my-beer Mode), and the coordinator never coordinates another milestone's issue in its place. (b) Stop the run and report: today's behaviour widened; costs the owner a second start. *Adopter seam:* skill text only; touches step 1, not the step 2/4 lines #541 rewrites.

**D4. Compare for a ruling on no run.** (a) *Recommended:* `judge.md:3` gains: when the question rules on no implementing run (milestone scope or order, a status label), write `Compare: not applicable (no run ruled on)` in the ruling instead of saying the output is missing; the last paragraph's own-run record stands. (b) Compare the judge against the coordinator run: ranks a run the judge does not rule on, meaningless. *Adopter seam:* contract text only.

**D5. One first milestone after an order edit.** (a) *Recommended:* `judge.md:7` gains: after an `Order:` edit run `ateam state sync` and `ateam state next`; when it reports the order ambiguous or a cycle, edit `After:` lines so one ordered milestone is first, and quote old and new lines in the ruling. The #543 judge did exactly this by hand. (b) Leave it to the queue-check split (comment 2): catches a dangling `After:` later, not the ambiguity the edit causes now. *Adopter seam:* contract text only.

**D6. Spec placement.** (a) *Recommended:* two new Requirements, *Milestone-scoped next issue* (D1, D2) and *Named milestone routing in coordinate and judge* (D3–D5), leaving *Shared computed next issue* untouched (it sits at the 500-character warning limit) and avoiding *Optional coordinator role*, which #541 and #557 both replace wholesale, so archives do not race. (b) Modify those two Requirements: the coordinator one would lose scenarios to whichever archive lands second.

## Risks / Trade-offs

- Textual conflicts with PR #562 in `.agents/skills/coordinate/SKILL.md` and `templates.go` (different paragraphs), and with #560/#562 in `coordinator_test.go` (new function here). Whoever merges second merges `main`.
- A title match is exact: `v0.4.12` alone does not match `v0.4.12 herdr app / host fixes`; the coordinator copies the title from `next`'s `no order:` line or the forge.

## Migration Plan

One PR; nothing migrates.

## Open Questions

None beyond D1–D6; each carries a recommended option ruled through the proposal approval.
