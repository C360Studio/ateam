# Design: gate-draft-findings-605

## Context

Read this session at `17fb68e`:

- `internal/review/gate.go:442-450` — the review check's verdict switch: no findings passes; `case pull.Draft` prints "a review finding does not fail a draft" and returns `false` (no failure); otherwise `FAIL`. This is the only place findings are forgiven.
- `internal/review/gate.go:33` — the package comment already describes the rule as applying to "a non-draft code pull request".
- `internal/review/gate_github.go:283`, `internal/review/gate_gitea.go:252` — `pull.Draft` is read from the live forge when the gate runs, not from the event.
- `.github/workflows/merge-check.yml:31,78` and `.gitea/workflows/merge-check.yml:31,76` — both the probe and the `Merge check` job skip on `github.event.pull_request.draft`, the flag at event time, and rename the skipped job so no draft head carries a check named `Merge check` (#250).
- `.github/workflows/merge-check.yml:10` — triggers include `ready_for_review` and `edited`, so marking ready reruns the check.
- `internal/review/gate_test.go:666-667` — the `draft` case asserts exit 0 with "does not fail a draft (1 above)" on both forges.
- `internal/bootstrap/mergecheck_test.go:649-652` — the script-level `draft` subtest asserts a pass.
- Issue #605: trigger is a non-draft code PR with a `reviewed-by:` line (so the probe answers `awaiting=false`) and no record, then `gh pr ready --undo` within ~30 s of an `edited` event.

## Goals / Non-Goals

Goal: no run of the gate exits 0 while it has review findings. Non-goals: the workflows' skip conditions and job names, the probe, PR #626's base/retarget work.

## Decisions

**D1. How the window closes.**
- A (recommended): delete the `case pull.Draft` branch. Cost: three lines in `gate.go`, two test expectations. Blast radius: a draft that became one after the event now shows a red `Merge check` at its head instead of a green one; a draft cannot merge, and marking ready reruns the check (`ready_for_review`). `task merge:check -- <n>` run by hand on a draft now exits 1 listing findings. Forecloses: nothing; the workflows still skip drafts before the gate starts, so the branch only ever mattered in this race or a hand run.
- B: pass the event's draft flag to the gate (an env var set in both `merge-check.yml` files) and exit 2 when it differs from the live flag. Cost: a new option in `GateOptions`, edits to both workflows (more gate files), tests for the mismatch. Forecloses: nothing A does not; it keeps a draft hand run at exit 0, which hides findings a developer would want to see.
- C: keep the branch but only for hand runs (no `GITHUB_ACTIONS`). Cost: an environment-dependent verdict in a gate; a CI rerun on a draft would still pass. Not recommended.
- Adopter seam: adopters run the gate from `ateam` built at their base commit; after upgrading, a hand `task merge:check` on a draft reports findings as a failure. Doing nothing keeps the race open.

**D2. Spec.**
- A (recommended): no spec delta. `openspec/specs/harness/spec.md:513` (*Merge gate and CI workflow enforcement*) already requires non-draft code PRs to carry the lines and record, and never promises a draft pass; the test cites that Requirement.
- B: ADD a Requirement "the merge check never exits 0 with findings". Cost: a delta beside PR #626, which also edits the merge-gate Requirement; risk of collision. The mutation check already protects the invariant.

## Risks / Trade-offs

- A draft whose check went red in the race stays red until marked ready; that is a true result (the findings exist), not a false block.
- The fix runs only once merged: the `Merge check` job builds `ateam` from the base commit, so this PR's own run judges it with the old code.

## Migration Plan

None. Merge after PR #626; merge `main` before asking for the gate approval.

## Open Questions

None beyond D1 and D2, each with its recommendation above.
