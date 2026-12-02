# Design: invariant-siblings-522

## Context

Read this session at `9a9d871`:

- `.agents/contracts/developer.md:5` — "fix findings yourself and request a fresh review after any commit…"; nothing asks the author to look past the cited path.
- `.agents/contracts/reviewer.md:7` — a first review reports "a concrete failure mechanism, location, minimal correction and verification": one location per finding.
- `.agents/contracts/reviewer.md:9` — the blocking bar (#410); unchanged here.
- `.agents/contracts/reviewer.md:11` — "From the second round on, first confirm that each finding of your previous record is closed…".
- `internal/bootstrap/review.go:21,46,48,50` — the same sentences in the templates `ateam init` writes; `internal/bootstrap/review_test.go:151` (`TestCanonicalReviewContracts`) fails on any drift between template and repository copy.
- `.agents/skills/review-pr/SKILL.md:35` — the skill defers the later-round rule to the contract ("as the reviewer contract's later-round rule says"), so it needs no edit.
- `cmd/ateam/reviewlaunch.go:494-500` — `rereviewText` asks the reviewer to "confirm each finding of your record is closed"; still true after this change.
- `cmd/ateam/reviewlaunch.go:402` and `internal/state/forge.go:331` — the #411 round stop counts `REQUEST CHANGES` records from the sync cache; it would host D4's warning.
- `.agents/protocol.md:45` — "a `REQUEST CHANGES` round appends its tasks to that change": tasks exist only on a PR with an OpenSpec change.
- `AGENTS.md` § 3 and `.agents/rules-index.md:40` — the reviewer-bar row; neither file has a developer row for review rounds.
- Issue #522 evidence: semsource#483 and #488, three rounds each, one invariant per PR, each round a sibling path.

## Goals / Non-Goals

Goals: the first rejecting round scopes the whole fix; the author proves every sibling path before round two. Non-goals: the blocking bar, the round cap, #523, any gate file, a parsed note or record grammar.

## Decisions

**D1. The author's invariant note.**
- A (recommended): one PR comment after a `REQUEST CHANGES` record and before requesting the next round; per blocking finding: the invariant, every other path that must hold it (callers, sibling handlers, entry points) with what was checked at each, and the test covering each path. Prose. Cost: one contract sentence in two copies. Works on every PR, with or without an OpenSpec change.
- B: append the note to the change's `tasks.md`, where protocol § 2 step 5 already puts the round's tasks, so the reviewer reads it in `<record>..<head>`. Cost: none extra. Forecloses: PRs with no OpenSpec change have no `tasks.md`, so they get no note.
- Adopter seam: rerunning `ateam init` ships the sentence; an adopter who does nothing keeps the old contract and the old one-path fixes.

**D2. Reviewer names the class.**
- A (recommended): when a finding is one instance of a class, the record names the invariant and the sibling paths the reviewer did and did not check. Cost: one sentence in two copies. The reviewer is not required to check every sibling; it says which it skipped, so the author's note starts from a list.
- B: require the reviewer to check every sibling before posting. Cost: longer rounds on large diffs (semsource#483 touched 103 files); turns the reviewer into the author of the fix scope.
- Adopter seam: as D1.

**D3. Round two reads the note.**
- A (recommended): extend the later-round sentence: confirm each finding closed on every path the author's note lists; a sibling path the note omits and the reviewer finds broken is that finding still open. Cost: contract wording only; the re-review message already says "confirm each finding … is closed".
- B: also add "and every path the author's invariant note lists" to `rereviewText`. Cost: a binary string, its test and the "Re-review message" scenario. Gains only for a same-session reviewer that does not reread the contract.
- Adopter seam: none beyond D1.

**D4. Mechanical warning (issue ask 3, optional).**
- A (recommended; decided by judge-522 on PR #576, 2026-12-02): not in this change. A check for "any author comment after the latest record" is satisfied by the handoff block `ateam state handoff` posts on the PR (`.agents/protocol.md:102`), so a useful check needs a marker line (for example `invariant-note: <record-sha>`) that sync caches and every adopter must learn. No caller needs it until notes are seen to go missing.
- B: add that marker, cache it beside `Rejections`, and print a stderr warning from `ateam review request` on round two or later when absent. Cost: a state field, a parser, a warning, tests and a scenario; new surface adopters inherit.

## Risks / Trade-offs

- A note listing paths can still miss one; D3 counts that as the open finding, so the third-round stop still fires when the author keeps missing siblings.
- "Path" and "invariant" are judgment words; the note is evidence for the reviewer, not a proof.
- Prose notes are not machine-checked (D4 A); the contract is the only control.

## Migration Plan

None: contract wording and two rule rows. Open PRs and records stay valid.

## Open Questions

- D4: decided A (defer the marker and warning) by judge-522 in the PR #576 comment of 2026-12-02T20:37:33Z; revisit only if later rounds are seen to proceed without the note. No question remains open; the proposal approval itself is still pending.
