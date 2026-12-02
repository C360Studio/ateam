# Proposal: reviewer-ponytail-538
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:dd034fb64373

## Track

`design`: it adds a `model-review` Requirement and changes the reviewer contract `ateam init` ships to adopting repositories. It touches no gate file and no Go behaviour beyond the contract template.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. A marked, issue-linked interim is judged against the base, not against its eventual fix.** When the diff adds code marked as a deliberate shortcut tied to an open issue, a finding on it blocks only if some supported input now does worse than before the pull request. "The interim is not yet as good as the real fix" goes under `Non-blocking:`, and the author adds it to the linked issue instead of opening a new one.
- **D2. A finding that is one case of a family names the whole family in the first round.** When the inputs or states that break the same rule are several (for example trust absent, trust misreported, trust stale), the first record lists all of them and the smallest correction that closes them together, instead of the one case the reviewer hit first. This sits beside #522's rule for sibling code paths; whichever lands second folds the two into one sentence.
- **D3. No new wording for "hardening versus blocking".** The contract already asks every finding for a concrete failure mechanism and a minimal correction, which is the Ponytail test for defensive code; this change only points the reviewer at the ladder in `AGENTS.md` rather than restating it. (Ruled by a judge on PR #580, 2026-12-02.)
- **D4. The `review-pr` skill is not edited.** It already names the Ponytail ladder and sends the reviewer to the contract first, so the three ateam copies of the skill stay as they are.

## Why

On boxbotix/bbstack#126 (ateam v0.4.11, 2026-12-01) a version-pin pull request took three, then four, `REQUEST CHANGES` rounds, each a stricter version of one finding about a `shortcut:`-marked workaround for #529. Each finding was correct, but round 1 had the source in hand and could have named all of them. The reviewer contract carries the blocking bar but not the ladder that binds implementers and, with #532, judges.

## What Changes

1. Reviewer contract (repository copy and the `ateam init` template): one paragraph after the blocking bar, per D1–D3.
2. `AGENTS.md` and `.agents/rules-index.md`: the reviewer-bar row names the interim rule and the first-round family.
3. One ADDED `model-review` Requirement with scenarios.

## Scope & Non-Goals

- **In-bounds:** `.agents/contracts/reviewer.md`, `internal/bootstrap/review.go`, `internal/bootstrap/review_test.go`, `AGENTS.md`, `.agents/rules-index.md`, the change's spec delta.
- **Non-goals:** the blocking bar's clauses (#523, PR #578) and the round cap; #522's sibling-path rule and invariant note (PR #576); the judge (#532, PR #579); the `review-pr` skill (D4); any gate file or parsed record field.

## Definition of Done

- A bootstrap test asserts the paragraph's literals in the reviewer contract `ateam init` writes; `TestCanonicalReviewContracts` keeps the repository copy equal; `task mutate:check` detects dropping the paragraph from the template.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived after the approving record.
