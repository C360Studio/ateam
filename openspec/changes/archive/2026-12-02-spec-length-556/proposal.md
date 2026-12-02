# Proposal: spec-length-556
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:86e253d077d4

## Track

`quick`: it rewords one existing `harness` Requirement (no new Requirement, one capability), adds no command, flag or exported surface, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A spec Requirement written over 500 characters in an open change stops `task spec:check` with a failure instead of a warning** (recommended). The developer has to shorten it while the pull request is a draft, so the reviewer and any judge read the wording that will land in `openspec/specs/`. Today the same Requirement only prints a warning that is easy to miss, OpenSpec lets it through until archive, and the developer then rewords it alone after the review. An adopting repository that upgrades ateam with such a change in flight sees `spec:check` turn red until it is cut; OpenSpec 1.14 and later would refuse that change at archive anyway. The other option, keeping the warning and printing it louder, leaves the archive-time rewrite possible.
- **ateam measures the Requirement as the change writes it, and does not rebuild the merged spec first** (recommended). OpenSpec's archive copies an added or modified Requirement whole, so the change's own text is exactly the text that lands. A dry run of the archive, as the issue suggests, would add a step and a dependency on the OpenSpec command for the same answer.
- **A scenario step over 60 words still only warns.** OpenSpec does not refuse long steps, so there is nothing for archive to break.

## Why

#556: on SemEngine PRs #826 and #827 the Requirements that reached `openspec/specs/` were reworded in the archive commit, after the approving review, because OpenSpec refused them there as over 500 characters. Reproduced from the deltas at each PR's last reviewed commit (`9342a982`, `d97a4f1b`):

- Every over-long Requirement was in a `## MODIFIED Requirements` section (528 and 632 characters on #826; 669 on #827).
- OpenSpec 1.14.1 (SemEngine's pin) checks length on ADDED delta Requirements only and deliberately skips MODIFIED (`validator.js:255-265`); after archive it checks the main spec, where over 500 is a WARNING and `--strict` fails. So change-time strict validation passes and archive fails.
- ateam v0.4.10 (SemEngine's pin) already measured both ADDED and MODIFIED (#398) and printed `warning: … is 669 characters, over the limit of 500`, but `spec:check` exited 0, so nothing stopped the review.

## What Changes

1. `ateam state spec-check` exits 1 when an ADDED or MODIFIED delta Requirement body is over 500 characters, naming the spec file, the Requirement and its length. The scenario-step warning is unchanged.
2. The `harness` Requirement *Proposal decisions section and spec text length* and its length scenario say so; `docs/daily-use.md` drops the Requirement from its warn-only list.

## Scope & Non-Goals

- **In-bounds:** `internal/state/openspec.go`, `internal/state/decisions_test.go`, `docs/daily-use.md`, this change's spec delta.
- **Non-goals:** measuring main specs already in `openspec/specs/` (OpenSpec's strict run, which `spec:check` invokes, covers them from 1.14), replaying deltas or running an archive dry run, the UTF-16 versus rune counting shortcut, and failing on long scenario steps.

## Definition of Done

- `TestDeltaSpecLengthWarnings` requires exit 1 at 501 characters (ADDED and MODIFIED) and exit 0 at 500, in REMOVED, and for a 61-word step. `task mutate:check` reports `detection` with the failure removed.
- `task verify`, `ateam doctor --check` and `ateam bench --selftest` are green, and the change is archived per the Close rule.
