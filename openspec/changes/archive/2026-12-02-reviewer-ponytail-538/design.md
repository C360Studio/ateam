# Design: reviewer-ponytail-538

## Context

Read this session at `9a9d871`:

- `.agents/contracts/reviewer.md:7` — a first review reports "a concrete failure mechanism, location, minimal correction and verification" for each finding.
- `.agents/contracts/reviewer.md:9` — the blocking bar (#410): regression, corruption, spec/contract violation, never-cut breach, missing verification; every other finding `Non-blocking:`, filed as a follow-up issue before merge. Nothing mentions `shortcut:` code or a family of cases.
- `internal/bootstrap/review.go:46,48` — the same two sentences in the template `ateam init` writes; `internal/bootstrap/review_test.go:151` (`TestCanonicalReviewContracts`) fails on drift between template and repository copy.
- `AGENTS.md:22` — implementers mark deferrals `// shortcut: <the limit>, <when to upgrade>`; `AGENTS.md:24` — "Defensive code names the concrete failure it prevents and how that failure occurs."
- `AGENTS.md:89` and `.agents/rules-index.md:40` — the reviewer-bar rule row; #522 (PR #576) and #523 (PR #578) also edit it.
- `.agents/skills/review-pr/SKILL.md:10` — "Read the reviewer contract first"; `:22` — "Pragmatic, idiomatic, simple yet thorough code beats complex or clever code (the Ponytail ladder)". Copies: `internal/bootstrap/templates.go:593` and the AIP variant in `internal/bootstrap/reviewrecord.go:32`.
- `openspec/specs/model-review/spec.md:322` — *Review blocking bar and round scope*, which #523 MODIFIES; this change ADDs a Requirement instead so the two deltas do not collide.
- In flight: #522's design D2 (`.worktrees/claude-invariant-siblings/openspec/changes/invariant-siblings-522/design.md`) — the record names the broken rule and the sibling *places* checked and unchecked. #523's D1 scopes the corruption and never-cut clauses to a defect the diff introduces, worsens or hides.
- Issue #538 evidence: bbstack#126 rounds 1–3 (trust gate false negative → untrusted checkout proceeds → stale or missing approvals), then a fourth round on JSON quoting in the same interim.

## Goals / Non-Goals

Goals: a reviewer judges a `shortcut:` interim by what it makes worse, and names a finding's whole family of cases in round one. Non-goals: the bar's clauses (#523), sibling places and the author's note (#522), the judge (#532), the round cap, any parsed field.

## Decisions

**D1. Proportionality for `shortcut:` interims.**
- A (recommended): a finding on code the diff marks `shortcut:` with an open linked issue blocks only when a supported input does worse than on the base; falling short of the issue's eventual fix is `Non-blocking:`, recorded on that issue rather than a new one. Cost: one sentence in two copies. Blast radius: every adopter's reviewer. Forecloses: blocking an interim for not being the real fix.
- B: exempt `shortcut:` code from blocking except for security. Cost: same text. Forecloses: a hazard the interim itself adds (bbstack#126 round 2, an untrusted checkout proceeding where the base refused) would no longer block.
- C: no text; rely on #523. #523 scopes clauses to what the diff introduces, and an interim's code is all introduced, so it does not cover this case.
- Honesty note (modelled from the issue text, not read from bbstack#126): under A, rounds 2 and 3 there still describe inputs that do worse than the base, which refused every worktree. A alone would not have saved those rounds; D2 moves them into round one. A stops the next step: asking the interim to grow toward the upstream fix.
- Adopter seam: rerunning `ateam init` ships the sentence; doing nothing keeps today's contract.

**D2. Whole family on round one.**
- A (recommended): when the cases breaking one rule are several inputs or states, the first record names the family and the smallest correction that closes all of it. Cost: one clause. Overlaps #522 D2, which names sibling *places*; a family of cases at one place (bbstack#126's trust gate) is not obviously a place. Whichever of #522 and this change lands second merges `main` and folds both into one sentence naming "places or cases".
- B: no text; wait for #522. Cost: zero now. Forecloses: the one-place, many-inputs family until someone rewords #522's sentence; if #522 is rejected, nothing covers it.
- Adopter seam: as D1.

**D3. Hardening versus blocking.**
- A (decided 2026-12-02 by judge codex (gpt-6-astra, high), PR #580 comment): no separate sentence. `reviewer.md:7` already requires every finding's concrete failure mechanism and a *minimal* correction; the D1–D2 paragraph opens by pointing at the Ponytail ladder in `AGENTS.md` (loaded by every host), so `AGENTS.md:24`'s defensive-code test reaches the reviewer without a second copy. Cost: zero extra text. Note: bbstack#126's round 3 did name a concrete failure, so a separate sentence would not have changed it either.
- B: add "a correction that adds defensive code blocks only when the finding names the concrete failure and how a supported input reaches it". Cost: one more sentence, a near-copy of `reviewer.md:7` and `AGENTS.md:24`.
- Adopter seam: an adopter's `AGENTS.md` from `ateam init` carries the ladder (`internal/bootstrap/templates.go:181`); one that removed it gets only the pointer.

**D4. The `review-pr` skill.**
- A (recommended): no edit. The skill reads the contract first (`SKILL.md:10`) and already names the ladder (`:22`); #523 leaves it alone for the same reason.
- B: copy the paragraph into the skill. Cost: three copies (repository, `templates.go:593`, the AIP variant) that `doctor --check` parity then holds equal; the issue's adopter interim (bbstack#127) shows drift there already fails parity.
- Adopter seam: none.

## Risks / Trade-offs

- "Does worse than the base" is a judgment; the reviewer must name the input, which the finding already requires.
- A reviewer may under-call a family; the third-round stop still fires, as today.
- Three in-flight changes edit the same contract paragraph and rule row; the second and third to land merge `main` and reconcile (rule row text, the #522 D2 sentence).

## Migration Plan

None: contract wording, one rule row and one ADDED Requirement. Open pull requests and records stay valid.

## Open Questions

None open. D3 was ruled A (no separate sentence; keep the ladder pointer) by a judge under `hold_my_beer` on PR #580, 2026-12-02.
