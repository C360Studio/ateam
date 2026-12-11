# Proposal: placement-note-q3-779
Approved-by:
Judged-by: codex (gpt-6.2-astra, medium) sha256:9aeac201dca5

## Track

`quick`: one existing Requirement in the `harness` capability gains a scenario and a sharper definition of a whole word; no Requirement is added, no exported surface or other capability changes, and no gate file is touched.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The prepare skill names the exact words of a placement note** (recommended (a)). When prepare places an issue in a milestone or reorders it there, its comment starts `placed in <milestone title>` (with the position when the order changed), so queue-check never reads it as an answer to an open question; a comment for a label-only edit describes the label change. Placement notes already written with other words, such as "moved to", still show as decided until reworded by hand. (b) Also teach queue-check the words "moved to", "moved from" and "ordered", so old notes stop showing; a real owner ruling worded as a move, on an issue still marked as needing a decision, would then be missed.
- **A hyphenated milestone name must match whole** (recommended (a)). A note naming `v0.1.0-alpha.19` counts as a placement in that milestone, and no longer in `v0.1.0-alpha.1`; a milestone whose first word is `pilot` is no longer found inside `pilot-run`. (b) Split names at hyphens as today and compare only the part before the first hyphen, so `v0.1.0-alpha.19` and `v0.1.0-beta.2` look alike.

## Why

#779 (v0.6.3 State and queue correctness): on SemEngine a prepare run that followed the skill left six false Q3 findings ("a decision is recorded") on `status:needs-decision` issues. The #678 exemption never matches a pre-release milestone title, because the whole-word check splits at hyphens, and accepts four verbs the skill never names.

## What Changes

1. `internal/state/forge.go`: `hasWord` keeps inner hyphens in a word and trims them at its ends.
2. `.agents/skills/prepare/SKILL.md` § 4 step 5: when an issue is placed in a milestone or reordered within it, the change description starts `placed in <milestone title>` with the position if its order changed; a label-only edit describes the actual label change.
3. `openspec/specs/harness/spec.md` *Recorded decision lines*: the whole-word definition and a pre-release scenario.
4. `internal/state/forge_test.go`: the issue's reproduction rows as `TestPlacementRecord` cases with literal expectations, and a queue-check case.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** new placement verbs (decision (b)); rewording existing forge comments; an issue moved out of every milestone (it has no title to match, as today); Gitea-specific paths (the parser is forge-neutral).

## Definition of Done

- With each row's stated milestone, the control and rows 2–3 of #779's table produce no Q3 finding as written. For rows 4–5, the equivalent notes prepare will emit, beginning `placed in v0.1.0-alpha.19` and `placed in later`, both produce no Q3 finding. Historical `moved from` notes keep their current classification.
- Mutation check: splitting at hyphens again is a `detection`.
- `task verify` and `ateam doctor --check` green.
