# Design: judge-yes-with-edits-799

## Context

- `.agents/contracts/judge.md:5`: a judge stays read-only except its record and the edits its question rules, for a proposal its `Judged-by:` line and the hold.
- `.agents/contracts/judge.md:7`: on a proposal the judge works in the developer's worktree while the developer run is stopped, writes `Judged-by:` at the digest `ateam state spec-queue` prints, removes the hold, leaves both uncommitted and quotes the line.
- `.agents/contracts/judge.md:9`: with Ponytail mode on, a judge names every unneeded mechanism "with replacement wording that removes it. While one remains, answer No with that wording and write no `Judged-by:` line". No rule tells a later judge to rule on the edit rather than the whole change.
- `.agents/contracts/coordinator.md:7,9`: a third judge No on one change stops for the owner; approvals and "cannot decide" do not count.
- `.agents/skills/coordinate/SKILL.md:70`: the coordinator counts Nos before starting a judge. `:72`: the judge prompt carries "paths and links"; nothing asks for earlier rulings on the change. `:76`: before a judge the coordinator records the worktree's `HEAD`, `git status --porcelain` and `git diff HEAD`, and afterwards allows only the inserted `Judged-by:` line and the removed hold; any other difference voids the ruling. `:78`: it then messages the developer run to commit them.
- `.agents/contracts/developer.md:11`: before committing a judge's edits the developer confirms `git diff` changes only those two lines, the line matches the comment and `ateam state spec-check` passes.
- `internal/state/openspec.go:723-727,756,767`: `spec-check` prints `warning: openspec/changes/<id>/...` for a proposal over 60 lines, a design over 120, a thin decision bullet and long scenario steps, and exits 0. Nothing runs it before a judge starts.
- `internal/state/gates.go:41`: the board lists a ruling from any unfenced `Ruling:` line; `Ruling: Yes, with these edits` needs no parser change.
- `internal/bootstrap/embedded.go:12-16`: init ships the repository's own contracts; `internal/bootstrap/coordinator_test.go:64,235` pin judge and round-limit text.
- Evidence: #799's table and links (semengine PRs 978, 979, 984, 991, 993).

## Goals / Non-Goals

Goal: a correct design with a wording fix costs one judge run, later rounds converge on the edit, and no judge reads a change a mechanical check already flagged. Non-goals are in the proposal.

## Decisions

**D1: who applies the judge's wording (judge ruling: B).**
Ruling: https://github.com/C360Studio/ateam/pull/802#issuecomment-7698868405 (codex, gpt-6.3-astra, medium). Its wording, which the contracts take: "Only for a correct, simplest design with wording-only changes, the judge supplies exact old/new pairs in the change's documents. Keep that judge session open while the developer applies exactly those pairs, then pauses again. Check the full diff against the pairs before the same judge writes the resulting digest's `Judged-by:` line and removes the hold. Any mismatch leaves the proposal unapproved."
Option B (ruled): the judge posts `Ruling: Yes, with these edits` with the pairs and writes nothing. The coordinator keeps its session open (it already keeps helpers across fixes, `coordinate/SKILL.md:26`) and messages the developer run, which applies exactly the pairs in one commit, pushes and hands off `holding`. The coordinator then messages the same judge, which checks the full diff since the head it ruled at against the pairs and, on a match, writes `Judged-by:` and removes the hold uncommitted, as today, posting a comment that quotes the line; on a mismatch it posts a No naming it. The existing coordinator pre/post check (`:76`) and developer commit check (`developer.md:11`) apply unchanged to that last step. Only the completed approval counts as yes with edits. Cost: one live judge slot held across the developer's edit; if that session ends first, a fresh judge rules at the new digest under D2.
Option A: the judge applies its own pairs. One step fewer, but widens judge writes beyond the two edits `judge.md:5,7` allow and departs from #799 item 1, which assigns the edit to the developer.
Option C: a new subcommand verifying a diff against pairs. New surface for a check the judge does by reading `git diff`.
Either way the judge is the author of the words; a diff check establishes fidelity, never meaning, so a change of behaviour, scope or design needing judgment stays a No.
Adopter seam: an adopter's coordinator and judge pick up the new text on their next `ateam init` refresh; with the old contracts, judges keep answering Yes or No and nothing breaks.

**D2: what a later judge rules on (judge ruling: A).**
Option A (ruled): when the evidence names earlier rulings on the change, the judge first checks each change they named was made; a new point blocks only when the edit introduced it or a real input reaches it (the fix-or-disclose test `judge.md:9` already uses); any other new point goes under `Non-blocking:` and does not stop a Yes. The coordinator lists earlier ruling links in the prompt. Cost: a later round can no longer block on an unneeded mechanism round one missed; the simplicity bar rests on the first ruling.
Option B: give the later judge only the diff since the last ruling. Cheaper to read, but it cannot tell whether the edit fits the rest of the change, and a correctness error a real input reaches would go unseen.
Option C: no rule; the three-No cap already bounds it. That is today's behaviour, which #799 measured not converging.
Adopter seam: none beyond D1's.

**D3: where the mechanical check sits (judge ruling: A).**
Option A (ruled): the coordinator runs `ateam state spec-check` in the developer's worktree before a proposal judge; a non-zero exit or a `warning:` line naming the change's directory goes back to the developer run, starts no judge and counts as no ruling. The developer contract also asks for a warning-free check at the proposal hold, so the round trip rarely happens. Contract text only.
Option B: make `spec-check` fail past 60 or 120 lines. A Go change that also hits the owner path and every adopter's `task verify`, where the warning was chosen on purpose.
Option C: let the judge bounce it. Still spends a judge run, which is the cost #799 names.
Adopter seam: none beyond D1's.

## Risks / Trade-offs

- D1 holds a judge slot across the developer's edit, and the judge approves wording it supplied; its diff check proves the developer applied the pairs, not that they mean what the judge intended.
- A judge may label a design change as "wording". The bar is the same as today's Yes: correct and simplest; edits needing the developer's judgment stay a No.
- D2 can let a missed unneeded mechanism through a later round; review of the code still applies.

## Migration Plan

None. Changes in flight keep their rulings; the next judge started reads the new contract.

## Open Questions

None open. All three were ruled by the judge on 2026-12-14 (https://github.com/C360Studio/ateam/pull/802#issuecomment-7698868405): D1 B with the same judge, D2 A, D3 A. Proposal approval stays a separate ruling.
