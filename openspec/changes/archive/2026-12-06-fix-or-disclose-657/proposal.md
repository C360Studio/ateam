# Proposal: fix-or-disclose-657
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:6d5f991ade69

## Track

`quick`: instruction text only (`AGENTS.md`, `.agents/skills/ponytail/SKILL.md`, `.agents/contracts/` and their shipped copies in `internal/bootstrap/templates.go` and `internal/bootstrap/review.go`). It adds no Requirement, changes no spec, adds no command, flag, file or setting, and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Who decides fix or disclose** (recommended: you). When a real input or use that the product's users already have reaches a gap, the choice between fixing it and documenting it as unsupported comes to you, with who hits the case, what the fix is and what it costs in schedule. Ladder step 1 no longer cuts it for lack of a spec scenario, and a judge never rules it out on simplicity: it rules the simplest fix, or answers "cannot decide". In hold-my-beer mode the coordinator asks you before starting any judge on it; the judge then rules only on the simplest design for the option you chose. Surplus mechanism (the #532 rule) is unchanged. The other option lets a judge rule disclosure when the fix is costly, and you see it only at approval.
- **D2. What a silent disclosure costs at review** (recommended: it blocks). A diff that newly documents a reachable input as unsupported with no owner decision on record breaks the developer contract, so a reviewer blocks it under the existing contract-violation clause; the bar itself is unchanged. A developer may still recommend the note, saying who hits the case and what the fix costs. A disclosure you choose names an open issue placed in a milestone. The other option lists it `Non-blocking:`, so it can merge before you hear of it.
- **D3. The hook's compact ladder** (recommended: unchanged). `ateam hook` keeps "1) Need to exist?" as it is: the full step 1 text in `AGENTS.md` is always loaded, and the reminder stays within its token budget and out of the hook's code. The other option adds "(mechanism, not users' inputs)", about 8 tokens per prompt, and a test edit in `internal/hook`.

## Why

#657 (semsource #577): the ladder's "name the caller or spec scenario" test, the judge's "name every mechanism no rule requires", and the skipped/risk footer all push a fix-or-disclose choice toward disclosure, and nothing pushes back. A judge ruled a real gap (9 `NewClient`-style calls, production callers included) note-only; only the owner's own question surfaced the schedule-against-capability trade, which is a milestone call.

## What Changes

1. Ladder step 1 (`AGENTS.md`, ponytail skill, both `templates.go` copies): it cuts mechanism, not capability; an input users already have is a need with or without a spec scenario, and declaring it unsupported is the owner's scope cut.
2. Judge contract: on fix or document, first ask whether a real input reaches the case; if so, rule the simplest fix or "cannot decide".
3. Developer contract: a disclosure of a reachable input needs an owner decision on record; recommend it with who hits the case and the fix's cost. Reviewer contract: one sentence naming the D2 finding.
4. Coordinator contract: fix-or-disclose is an owner gate, asked before any judge, with the three facts; a disclosure carries an open issue placed in a milestone.

## Scope & Non-Goals

- **In-bounds:** the files above and any wording test that pins a changed sentence.
- **Non-goals:** `internal/hook` (D3); the reviewer's blocking bar; reopening semsource #577; the coordinate skill beyond what the contract sentence needs.

## Definition of Done

- Each rule reads the same in the repository copy and its shipped copy; `AGENTS.md` stays under 24,000 bytes (15,519 at `e31001b`).
- `task verify`, `ateam doctor --check` green.
