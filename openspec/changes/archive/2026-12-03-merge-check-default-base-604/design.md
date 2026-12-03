# Design: merge-check-default-base-604

Drafted by claude (opus, medium), following the read-only design skill, from #604 and #603. Line numbers are at `17fb68e`.

## Context

- `.github/workflows/merge-check.yml:10-11` and `.gitea/workflows/merge-check.yml:10-11`: `on.pull_request` lists event types and no `branches:`, so both jobs run for a pull request on any base. Both jobs check out `github.event.pull_request.base.sha` (`:45`, `:92` GitHub; `:43`, `:90` Gitea) and build `ateam` from it; on a side base that commit is author-pushed.
- `.github/workflows/gate-files.yml:12-15` and its Gitea twin: same shape, `edited` added for retargets (#466). A rerun replaces the result only when it finishes; until then the pass earned against the old base stands at the head, as in #604.
- `.github/workflows/ci.yml`: `pull_request` on every base by design ("so stacked PRs are covered too"). Out of scope (proposal Non-goals).
- `internal/review/gate.go:280-296` `run`: reads `upToDate` first, then the review check (`:409` `review` reads `pullRequest`); `:421-424` a documents-only pull request passes the review check with no review, which is #604's trigger.
- `internal/review/gate_github.go:182-183` `upToDate` reads `repos/{owner}/{repo}/rules/branches/main`; `:258-283` `pullRequest` decodes `draft`, `changed_files`, `commits`, `body`, `head.sha`, `user.type`, not `base`.
- `internal/review/gate_gitea.go:138-142` `upToDate` reads `/branches/main`; `:233-252` `pullRequest` decodes no `base` either.
- `internal/review/forge.go:86-110` `verifyDefaultBase`: the dormant `ateam review check` path already refuses a pull request whose base is not the repository's `default_branch` ("A PR-controlled target branch must never select its own trust policy"). Precedent for D1 (a).
- Tests: `internal/bootstrap/mergecheck_test.go:1180` `TestMergeCheckWorkflowPinned` and `:1199` its sensitivity table (`mergeCheckWorkflowViolations`); `internal/bootstrap/gatefiles_test.go:204` `TestGateFilesWorkflowTrigger`; `internal/review/gate_test.go:204` and `:404` fake the two `main` reads, `:689` the null-rules case.
- Spec: `openspec/specs/harness/spec.md:881` *Merge check runs on pull-request state events*, scenario *Pinned merge-check workflow* (no base filter named).
- `git log -S'rules/branches/main'`: introduced by `196465d` (#156); no later change.

## Goals / Non-Goals

**Goals:** no pull request into a branch other than the default earns a `Merge check` or `Gate files` success that can stand at its head after a retarget, on GitHub and Gitea; the gate reads the default branch's rules by name.

**Non-goals:** judging stacked pull requests by their own base's rules (D1 (b)); `CI`; the ruleset itself.

## Decisions

**D1. Which bases the gate judges.**
- **(a) Recommended: the default branch only.** `branches: [main]` under `on.pull_request` in both `merge-check.yml`, so a side-base pull request gets no run and no result; a retarget to `main` is an `edited` event that starts the first run. The gate program adds a check before `upToDate`: read `base.ref` and `base.repo.default_branch` from the pull request (one read it already makes, both forges' pull payloads carry both), fail with `merge-check: pull request #N targets <base>, not the default branch <default>` when they differ, and pass `<default>` to `upToDate`, which reads `rules/branches/<escaped>` (GitHub) or `/branches/<escaped>` (Gitea). #603 reduces to that name. Cost: ~25 lines in `internal/review` plus fakes; four YAML lines. Blast radius: every pull request into a side branch loses its gate checks (it had no ruleset requiring them). Forecloses: protecting a second long-lived branch with ateam's gate; a team that wants that needs a new design.
- **(b) Any base, judged by its own rules** (#603's ask). Read `rules/branches/<base>`, build the gate from the default branch instead of `base.sha`. Cost: similar code, a second checkout step. It does **not** close #604: the forge stores the check result per head commit, not per base, so a pass earned on a side base still stands after a retarget until the `edited` rerun finishes. Closing that needs the result bound to a base, which neither forge's required-check model can express.
- *Adopter seam:* `ateam review gate` is what adopters run (semboids, semsource). A repository whose workflow has no filter now gets a failing `Merge check` on a side-base pull request instead of a pass, which is the fail-closed answer; one whose default branch is not `main` gets its real rules instead of an error. Doing nothing: the filter is this repository's; the program's check covers the rest.

**D2. `Gate files` on a side base.**
- **(a) Recommended:** the same `branches: [main]` filter in both `gate-files.yml`. Same window closed for the second required check. Cost: two YAML lines and a pin-test case. Blast radius: side-base pull requests lose a check nothing requires there.
- **(b)** Keep it on every base and rely on the `edited` rerun (#466). Leaves the 23-52 s stale pass on a retarget.
- *Adopter seam:* none; `scripts/gate-files.sh` is unchanged.

**D3. What the gate is built from.**
- **(a) Recommended:** keep `base.sha`. Under D1 (a) it is always a default-branch commit, so the issue's "build from the default branch" holds with no new step, and one head is judged by one program across reruns.
- **(b)** Check out `github.event.repository.default_branch`'s tip. Cost: a moving target: a merge to `main` between two runs at one head changes the judge without a push. Needed only under D1 (b).
- *Adopter seam:* none.

## Risks / Trade-offs

- Traced, not run end to end: Gitea's `branches:` filter on `pull_request` matching the base branch is from Gitea's workflow detector, not exercised here. A pin test proves the YAML, not the forge.
- `branches: [main]` is a literal; this repository's default is `main`. A fork that renames it gets no run and cannot merge (fail closed), and the program's check names the mismatch where it does run.
- The window main → side → main: the pass at the head was earned against `main`, and the return is an `edited` run; accepted.
- `CI`'s `Required` stays on every base; whether a side-base `Required` result can stand misleadingly after a retarget is not analysed here (follow-up issue if wanted).

## Migration Plan

None: the next push of `main` carries the filter; open side-base pull requests lose their gate checks until retargeted.

## Open Questions

- **OQ1 (owner ruling): D1, default branch only or any base by its own rules?** Recommended: (a). (b) leaves #604 open.
- **OQ2 (owner ruling): D2, filter `Gate files` too?** Recommended: (a).
