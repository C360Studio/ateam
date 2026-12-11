# Proposal: skill-wording-781
Approved-by:
Judged-by: codex (gpt-6.2-astra, medium) sha256:c6504d484455

## Track

`quick`: no design trigger applies. The change rewords existing skill text only: it adds no Requirement and touches no capability spec under `openspec/specs/`, adds no command, flag, field or file an adopter can reach (the adopter templates keep their paths and output formats), and touches no gate file, boot path or durability path. `design_paths` is unset in `.agents/review-policy.json`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **How much of each skill changes** (recommended (a)). (a) Edit only the passages where a reader gains clarity: name the actor when responsibility moves, put a condition before the action it controls, keep warnings and exceptions beside that action, and use one term per thing. Commands, identifiers, record fields, error messages, quoted decisions and may/must/might distinctions stay exactly as written, and each skill keeps its output format. A passage that already reads clearly stays untouched. (b) Rewrite every skill end to end in one style: a larger diff that is harder to check for equal meaning.
- **How the reviewer checks equal meaning.** The independent reviewer compares the old and new instructions for each skill in the diff and records whether the same evidence leads to the same actor, action and stop condition, including approval, posting, verdicts and worktree removal where applicable. The author writes no separate table of old and new sentences.
- **How the fixture check is done** (recommended (a)). (a) Reuse the existing tests that build the generated skill bodies and run `ateam init` in two disposable directories, one plain and one with `review_record: aip`, recording that the files hold the new text, the adapter links resolve and `ateam doctor --check` passes; a test that asserts wording keeps asserting the behaviour it covers. (b) Add a new test that pins every skill body: it would fail on every later wording fix.

## Why

#781 asks for clearer skill instructions in a release adopters can pin. The owner cut its paired measurement on 2026-12-11 ("i say keep it cheap; if we need to we can make it part of the benchmark milestone we already have", relayed by the coordinator); #781's body and the v0.6.4 milestone record the cut. What remains is the rewording, its equivalence review, the fixture check and the two pins.

## What Changes

1. The nine canonical skills in `.agents/skills/*/SKILL.md` (pickup, handoff, preflight, ponytail, review-pr, design, coordinate, prepare, cleanup).
2. The adopter templates for ponytail and preflight in `internal/bootstrap/templates.go`, and the `review_record: aip` review-pr body in `internal/bootstrap/reviewrecord.go`.
3. Tests that assert changed sentences, updated to the new literal while keeping the behaviour they check.

## Scope & Non-Goals

- **In-bounds:** the files above, the `.claude/skills/` and `.gemini/commands/` adapters only if a link breaks, and this change.
- **Non-goals:** the paired measurement (waived; milestone 34 if ever needed), contracts, protocol, `AGENTS.md`, runtime style settings, new checklists, and any behaviour change.

## Definition of Done

- The independent reviewer's record confirms, for every skill, that the same evidence leads to the same actor, action and stop condition; the fixture check, the existing record-parsing checks, `task verify` and `ateam doctor --check` pass.
- #781 records the baseline pin `v0.6.3` (`302cba7`) and its skill-file revisions before the archive commit, and the candidate pin (the v0.6.4 tag, or this pull request's merge commit) and its skill-file revisions once they exist after merge.
