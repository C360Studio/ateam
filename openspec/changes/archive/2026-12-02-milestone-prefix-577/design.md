# Design: milestone-prefix-577

## Context

Opened at `9a9d871`:

- `internal/state/next.go:117-122` `ComputeNextIn` passes only the cards to `computeNextIn` (`:128`). `:133-157` collects milestone titles from open issue cards only (`c.Column == "done"` cards are skipped at `:136`), so a milestone is known only through an open issue. `:186-188` calls `scopedMilestone` when a milestone is named.
- `internal/state/next.go:267-278` `scopedMilestone`: `strings.EqualFold` over those titles; no match returns `NextNoOpenIssue` (`:20`, "no open issue in milestone"), the same reason an empty milestone would give. This is #577.
- `internal/state/queuecheck.go:22-35` `MilestoneCount` / `MilestoneSnapshot`: the open-milestones listing (`state=open`, `:58`, `:117`) that sync already stores per forge in `State.ForgeMilestones` (`state.go:666-667`, set at `state.go:2680`, `:2748`, `main.go:478`, `web/server.go:926`). A failed read stores `Unavailable` and no items (`queuecheck.go:159-168`).
- `cmd/ateam/main.go:515-544` `runStateNext`: flag help at `:518` says "(case-insensitive)"; exits 1 only for `NextNotSynced` (`:541`), 2 for a bad argument, otherwise 0.
- `openspec/specs/harness/spec.md:1742-1760` *Milestone-scoped next issue*: whole title, case-insensitive; three scenarios.
- `.agents/contracts/coordinator.md:7` and `.agents/skills/coordinate/SKILL.md:14`: every `none` reason except `milestone has no order` stops the run, and step 1 keeps the reason for the owner. No text change is needed for the new reasons to stop the run.
- Tests: `internal/state/next_test.go:145` `TestComputeNextScopedToMilestone` (table; its `an unknown title` row asserts today's `NextNoOpenIssue`), `cmd/ateam/main_test.go:444` `TestStateNextRejectsUnknownArguments`.

## Goals / Non-Goals

**Goals:** a short milestone tag resolves when it is unambiguous; an unknown or ambiguous value can never read as an empty milestone.

**Non-goals:** fuzzy or case-insensitive prefix matching, any change to whole-title resolution (issue *Not asked*); milestone numbers; coordinator or skill text.

## Decisions

**D1. What counts as a prefix.** (a) *Recommended:* when no title equals the value (case-insensitive, unchanged), accept a title that starts with the value followed by a space, compared case-sensitively (`strings.HasPrefix(title, value+" ")`). `v0.4.13` matches `v0.4.13 Review, …`; `v0.4.1` does not, because `3` follows. Cost: a few lines; blast radius `next --milestone` only. Forecloses nothing: a looser boundary can follow. (b) Any non-alphanumeric next character is a boundary: `v0.4` would also match `v0.4.13 …` through the `.`, so a version-family prefix picks one release while it is the only one open and turns ambiguous when the next opens. (c) Case-insensitive prefix: the issue rules it out. *Adopter seam:* a value that used to report `no open issue in milestone` may now walk a milestone; with no space after it in any title, nothing changes.

**D2. Which milestones exist.** (a) *Recommended:* match against the union of the open-milestones listing sync already stores (`ForgeMilestones`) and the titles on open issue cards. A listed milestone with no open issue card resolves, then gives `no open issue in milestone` as today. When the listing read failed (`Unavailable`), only card titles are known and an empty open milestone reads as `no such milestone`; both are errors to a coordinator, so it still stops. Mark it `// shortcut: an empty open milestone reads as unknown when the milestones read failed, upgrade if a run trips on it`. Cost: one parameter; no new network call. (b) Card titles only: an empty milestone and a typo are indistinguishable, which fails ask 2. (c) A live forge call in `next`: adds network and a failure mode to a cache read that `RefreshWithBestEffortSync` already refreshed. *Adopter seam:* none; the listing is already synced on both forges (Gitea's tea fallback has none, which is the `Unavailable` path).

**D3. Reasons and exit.** (a) *Recommended:* `no such milestone: <value>` and `ambiguous milestone: <value> matches "<t1>", "<t2>"` (titles quoted and sorted, since titles hold commas), printed as `next: none (…)`; `runStateNext` exits 1 for both, as for `not synced`. Exported constants `NextNoSuchMilestone` and `NextMilestoneAmbiguous` hold the leading text; `NextAmbiguous` (order) is unchanged. (b) Exit 0 with the new text: a script or hook reading the exit code still sees success. (c) Exit 2: that code means a usage error (#543 D2). *Adopter seam:* a script running `next --milestone <typo>` now fails with exit 1; nothing in this repository does (`git grep 'next --milestone'` names only coordinator, skill and template text, tests and specs).

**D4. Spec placement.** (a) *Recommended:* MODIFIED *Milestone-scoped next issue*, restating its three scenarios unchanged and adding four (unique prefix, unknown, ambiguous, listed milestone with no open issue). (b) A new Requirement: splits one flag's behaviour across two Requirements.

## Generated checks

Decision: examples suffice. The grammar is one string compared with a short list of titles; the table covers each branch and boundary: exact case-insensitive match winning over a prefix, a unique prefix, a prefix followed by a non-space (`v0.4.1` vs `v0.4.13 …`), a case-mismatched prefix, two matches, none, and a listed title with no card. No order-dependent history or stated law is involved; titles are sorted before matching so card order cannot change the result.

## Risks / Trade-offs

- Exit 1 now means "not synced" or "milestone not resolved"; the printed reason tells them apart.
- An empty value keeps the unscoped walk; a whitespace-only value is not trimmed and matches nothing.

## Migration Plan

One PR; nothing migrates.

## Open Questions

None beyond D1–D4; each carries a recommended option ruled through the proposal approval.
