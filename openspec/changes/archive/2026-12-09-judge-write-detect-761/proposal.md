# Proposal: judge-write-detect-761
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:9d3185219ac7

## Track

`quick` under the recommended option: it edits the coordinator and developer contracts and the `coordinate` skill's prose, adds no Requirement or exported command, and touches no gate file, boot or durability path. Option (c) edits `.agents/hosts/herdr.toml`, a gate file, so choosing it moves this change to the `design` track and adds the owner's gate-files yes before merge.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Which judge writes count as stray** (recommended (a)). #761 says judges are read-only, but `.agents/contracts/judge.md` permits exactly the two writes it cites: on a proposal, the `Judged-by:` line and hold removal, left uncommitted for the developer (since #585, 2026-12-02); on milestone order, the `Order:` line and the issue's milestone (since #424). Both v0.6.0 judges stayed inside that list and quoted their edits in their rulings (#751 comment, 2026-12-08; PR #753 comment 7557624576). (a) Keep those permitted writes; anything else a judge writes voids its ruling and a fresh judge rules again, as you suggested. (b) Make judges fully read-only: the judge only comments, the developer writes `Judged-by:` from the ruling and the coordinator edits `Order:`, so any write at all voids the ruling; this moves edits to two other roles and rewrites the judge, developer, coordinator and skill text that splits them. Under (a) neither v0.6.0 case would have been voided; under (b) both would.
- **How a stray write is detected** (recommended: coordinator before-and-after comparison). Before starting a judge the coordinator records what the question could touch: the developer worktree's `HEAD` and `git status --porcelain` for a proposal ruling, and the milestone description and the issue's milestone and labels for a scope, order or status ruling. Before acting on the ruling it reads them again. A difference that is not an edit the judge contract permits for that question, quoted in the ruling, voids the ruling: the coordinator restores nothing, tells the developer run and the owner what changed, and starts a fresh judge once the developer worktree is clean at its head again (owed by the owner when the stray edit is in the worktree). The issue's `updated_at` is not compared: the judge's own ruling comment moves it. Option (c), a `-s read-only` sandbox for judges, is unverified (the judge must still run `gh` and reach the `hc` socket) and edits a gate file.
- **A developer never folds edits it did not make into its own commit.** In PR #753 the developer found the judge's uncommitted edits and committed them with the owner's approval (28a2d38), unsure where they came from. The developer contract's existing check (only the two lines, matching the ruling, `spec-check` passes, one commit naming the judge) now also applies when the developer finds such edits without the coordinator's message: it commits nothing and hands off `blocked` naming them.

## Why

#761: a later reader of v0.6.0 could not tell which run wrote the #751 `Order:` edit and the #753 `Judged-by:` line. Today nothing compares state before and after a judge, so a write outside the permitted list would go unnoticed until someone stumbled on it.

## What Changes

1. `.agents/contracts/coordinator.md`: one sentence that a judge's write outside its permitted edits voids its ruling, which a fresh judge redoes.
2. `.agents/skills/coordinate/SKILL.md` *Hold-my-beer Mode*: the before-and-after record and comparison, citing both v0.6.0 cases as worked examples of permitted writes.
3. `.agents/contracts/developer.md`: the judge-edits paragraph covers edits found without the coordinator's message.

## Scope & Non-Goals

- **In-bounds:** the three files above, their embedded copies' tests if any break, and this change.
- **Non-goals:** sandboxing or isolating judges (option (c), `.agents/hosts/`); an `ateam` helper for the comparison (no caller needs one yet; the skill's commands suffice); changing what a judge may rule.

## Definition of Done

- The coordinator contract and skill say a judge's stray write is detected before its ruling is acted on and the ruling is redone by a fresh judge; both v0.6.0 cases are cited.
- `task verify` and `ateam doctor --check` green; change archived per the Close rule.
