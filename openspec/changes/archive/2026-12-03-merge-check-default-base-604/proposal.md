# Proposal: merge-check-default-base-604
Approved-by: Coby Leuschke (2026-12-03) sha256:b3e86e65bd50

## Track

`design`: it edits gate files (`.github/workflows/`, `.gitea/workflows/`, `internal/review/`) and adds a Requirement to `harness`. It carries #604 and #603, which share one design. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The merge gate judges only pull requests into the default branch** (D1). A pull request into any other branch gets no `Merge check` and no `Gate files` run, so it can no longer earn a pass that stays on its head when it is later retargeted to `main`. The gate program itself also fails a pull request whose base is not the default branch, for repositories whose own workflow has no such filter, and reads the protection rules of the default branch by its real name instead of the literal `main`. Stacked pull requests still get `CI`; they get the two gate checks once retargeted. The other option judges each base by its own rules, as #603 asked, but cannot close #604's window, because a forge keeps a check result per head commit, not per base.
- **`Gate files` gets the same filter as `Merge check`** (D2). It has the same stale-pass window on a retarget today. The other option leaves it running on every base and relies on its `edited` rerun.
- **The gate keeps building from the pull request's base commit** (D3), which the filter makes a default-branch commit. The other option checks out the default branch's tip, which lets the program judging one head change between two runs.

## Why

#604 (critical, traced): `Merge check` runs for a pull request on any base and reports on its head. A documents-only pull request into a side branch passes with no review; retargeted to `main`, it carries the side branch's code, and the old pass stands at that head until the `edited` rerun finishes (23-52 s measured), long enough to arm auto-merge. On a side base the gate binary and policy are also built from an author-pushed commit. #603: the gate reads `main`'s rules whatever the base, and a default branch not named `main` gets the wrong rules or an error.

## What Changes

1. Both forges' `merge-check.yml` and `gate-files.yml`: `branches: [main]` under `on.pull_request`.
2. `ateam review gate`: read the pull request's base branch and the repository's default branch from the pull request; fail when they differ; read the rules (GitHub) or branch protection (Gitea) of the default branch by name.
3. Workflow pin tests and gate tests; one `harness` Requirement.

## Scope & Non-Goals

- **In-bounds:** the four workflows above, `internal/review/gate.go`, `gate_github.go`, `gate_gitea.go` and their tests, `internal/bootstrap/mergecheck_test.go`, `gatefiles_test.go`, this change's spec delta.
- **Non-goals:** `ci.yml` (stacked pull requests keep `CI` on purpose); the dormant `ateam review check` path, which already refuses a non-default base (`internal/review/forge.go:86`); `scripts/gate-files.sh`; branch protection or rulesets.

## Definition of Done

- A pull request whose base is not the default branch earns no `Merge check` or `Gate files` success on either forge: the pin tests require the filter, and dropping it gives `detection`.
- The gate fails a non-default base and reads a default branch named other than `main`, each shown by a gate test with a mutation giving `detection`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; the owner's gate approval; change archived per the Close rule.
