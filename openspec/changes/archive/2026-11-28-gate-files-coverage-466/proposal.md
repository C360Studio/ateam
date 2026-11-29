# Proposal: gate-files-coverage-466
Approved-by: Coby Leuschke (2026-11-28) sha256:c78f3eee7565

## Track

`design`: it touches gate files (`.github/workflows/`, `.gitea/workflows/`, `internal/review/`). Detail and options: `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The merge check's command code moves inside the protected directory (D1).** Today the code that starts the merge check (which forge it reads, which checks it demands, which token it uses) sits outside the files that need your approval, so a reviewed pull request can loosen it without asking you. After this change that code lives in a new folder inside the already protected review directory, so the list of protected paths you see in the rules does not change, and editing it needs your approval like the rest of the gate.
- **The merge check also confirms that `Gate files` is still required (D2).** Today it confirms only `Required` and `Merge check` are on `main`'s rules, so nothing notices if `Gate files` is dropped. After this change it fails, on GitHub and Gitea, when `main` stops requiring `Gate files`.
- **`Gate files` reruns when a pull request's description or base changes on GitHub (D3).** Today retargeting a pull request stacked on a gate-file pull request to `main` keeps its old pass. After this change it reruns, as the Gitea twin already does.
- **The spec text is edited in place (D4)**: the two harness merge-gate Requirements that already describe these checks are updated, rather than adding a third that contradicts them; this also brings in the Claude `/review-pr` adapter path #467 adds.

## Why

#466, from the whole-repository review at `review/whole/2026-11-28-7629666`: (1) `cmd/ateam/review.go` holds `reviewGate`, `gateForge` and `requiredChecks`, which the `Merge check` job builds and runs, and `scripts/gate-files.sh:24` does not match it; (2) both `merge-check.yml` files pin `ATEAM_REQUIRED_CHECKS` without `Gate files`; (3) `.github/workflows/gate-files.yml:13` lacks `edited`.

## What Changes

1. New package `internal/review/gatecmd` holds the `ateam review gate` entry (`reviewGate`, `requiredChecks`, `gateForge`, `reviewToken`); `cmd/ateam` keeps one dispatch line and calls its exported token read for `review check`.
2. `ATEAM_REQUIRED_CHECKS` adds `Gate files` (GitHub) and `Gate files / Gate files (pull_request)` (Gitea).
3. `.github/workflows/gate-files.yml` adds `edited` to its `pull_request` types.
4. Tests: the moved `cmd/ateam` tests move with the code; `internal/bootstrap/gatefiles_test.go` pins the trigger and the twin; a `gate-files.sh` case for a path under `internal/review/gatecmd/`.
5. `harness` spec: MODIFIED *Merge gate and CI workflow enforcement* and *Merge check runs on pull-request state events*.

## Scope & Non-Goals

- **In-bounds:** the files above, their tests, the spec delta.
- **Non-goals:** `cmd/ateam/main.go` and the `case "gate"` dispatch line (code review stays their control); `internal/state` forge detection the gate calls off Actions; changing the gate path list; `docs/adoption.md`'s `ATEAM_REQUIRED_CHECKS` example for adopters; #455, #456, #457, #467, which this composes with.

## Definition of Done

- A pull request changing only a file under `internal/review/gatecmd/` fails `Gate files` without approval; a `main` rule set without `Gate files` fails the merge check on both forges; the GitHub workflow lists `edited`.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule; the owner's `gate-change-approved` on the final head.
