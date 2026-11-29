# Proposal: compare-main-policy-509
Approved-by: Coby Leuschke (2026-11-29) sha256:4d0ce5c2724b

## Track

`design`: it adds a spec Requirement and changes what `ateam review compare` and `ateam review request` read in adopting repositories. It touches no gate file: the change lives in `cmd/ateam` and the judge contract, and the merge check keeps its own in-process comparison (`internal/review/gate.go:555`).

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The strength check rules by the policy on your default branch, not the one in the checkout it runs in.** A judge or developer on a branch cut before a policy change gets the same answer the merge check will give. The check reads your local copy of the default branch, so it is as fresh as your last fetch. It falls back to the checkout's own file only when no default branch exists locally.
- **Every strength check prints which policy it read.** When the checkout's own policy differs from the default branch's, it says so in a note, so a pull request that edits the policy can see that its new table is not the one in force yet.
- **The check never fetches.** It stays offline and fast; the line it prints names the branch commit it read, so a stale copy is visible.
- **The reviewer picker in `ateam review request` reads the same policy.** A developer always runs it from a claim branch, which is where the stale table bites.
- **The judge contract says to rule by the default branch's result.** If the strength check quoted in a judge's prompt names any other policy, the judge reruns it and rules by its own result.

## Why

#509. On semengine (2026-11-29), two judges started on branches cut before semengine PR #792 added `gpt-6.2-astra` to `frontier`. In both worktrees `ateam review compare` refused the model as unranked, because it reads the checkout's `.agents/review-policy.json` (`cmd/ateam/review.go:107`). One judge answered "cannot decide", the other checked main and ruled. The merge check in CI reads the base commit's policy (`.github/workflows/merge-check.yml:43-45`), so the branch's copy was never the one that counted.

## What Changes

1. `cmd/ateam`: one reader for the review policy that `compare` and `request` share, taking the default branch's committed file first.
2. `compare` prints a `compare: policy:` line and a note when the checkout's file differs.
3. The judge contract (and its generated template) gains one sentence.
4. Model-review spec delta: one ADDED Requirement.

## Scope & Non-Goals

- **In-bounds:** the above, their tests, and one line in `docs/model-review.md`.
- **Non-goals:** the merge check and `task merge:check` (both read the checkout they run in, which in CI is the base); `ateam review route` and the dormant `review check` path; fetching from the forge; any gate file.

## Definition of Done

- Tests, each with a `task mutate:check` detection:
  - a branch policy that does not rank a model which `main` ranks: compare passes, naming `main`'s policy;
  - a checkout whose policy differs from `main`'s prints the note;
  - no default branch ref: compare reads the checkout's file and says so;
  - `main` without a policy: `skipped: no policy`;
  - `review request` ranks eligible reviewers by `main`'s policy.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
