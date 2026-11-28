# Design: gate-files-coverage-466

Drafted by claude (opus, high) in the developer run, under the design skill. Read-only on the deliverable until approval; the owner rules. Each decision is open with a recommendation.

## Context

- `scripts/gate-files.sh:24`: the gate regex covers `.agents/review-policy.json`, the two scripts, both workflow directories, `internal/review/` and `.agents/hosts/`; nothing under `cmd/`.
- `cmd/ateam/review.go:30-31` dispatches `review gate` to `reviewGate` (`:156-195`), which picks the forge (`gateForge`, `:212-246`), reads the Gitea token (`reviewToken`, `:448-478`, also used by `reviewCheck` at `:352`), parses `ATEAM_REQUIRED_CHECKS` (`requiredChecks`, `:198-208`) and calls `review.Gate`. Both `merge-check.yml` jobs build this with `go build ./cmd/ateam` (GitHub `:52,100`, Gitea `:50,98`) from the base commit.
- `go list` at `064152b`: `internal/state` imports `internal/review`, and `gateForge`/`reviewToken` call `state.DetectForge` and `state.ReadToken`, so the three functions cannot move into `internal/review` itself (import cycle).
- The gate path list is repeated in `AGENTS.md:91`, `.agents/rules-index.md:42`, `.agents/protocol.md:94` and `openspec/specs/harness/spec.md:540`; `internal/bootstrap/gatefiles_test.go:130` exercises `internal/review/`. `internal/bootstrap/templates.go` (what `ateam init` writes) has no copy.
- `.github/workflows/merge-check.yml:106` pins `ATEAM_REQUIRED_CHECKS: Required,Merge check`; `.gitea/workflows/merge-check.yml:105` the two Gitea contexts; `internal/bootstrap/gatefiles_test.go:268-269` pins both lines; `openspec/specs/harness/spec.md:902` pins the GitHub value.
- Both forges check a subset, not an exact set: `gate_github.go:208` (`requires`, per check) and `gate_gitea.go:192` (`giteaProtection`, `slices.Contains`). The live GitHub ruleset 25475550 (`main-required-checks`, read this session) requires `Required`, `Gate files` and `Merge check`, so adding `Gate files` passes today.
- `.github/workflows/gate-files.yml:13`: `types: [opened, synchronize, reopened, ready_for_review, labeled, unlabeled]`; the Gitea twin (`:13`) adds `edited`; `gatefiles_test.go:283-284` is the twin-replacement pair for that line, and `:214` pins `labeled, unlabeled`.
- `gate-files.sh` reads the changed files from the API against the current base, so a stacked pull request's file list grows on retarget while the `Gate files` check run stays bound to the head sha; no rerun on GitHub (traced, not reproduced, as the issue says).
- Composition: PRs #500–#503 do not touch `cmd/ateam/review.go`, the workflows or `harness/spec.md`; #503 (D4 there) leaves the harness *document only when* clause to this change, which must gain `.claude/skills/review-pr/` once #503 lands.

## Goals / Non-Goals

**Goals:** every function the merge check's CLI entry runs on Actions is a gate file; the merge check notices `Gate files` leaving `main`'s rules; a retarget reruns `Gate files` on GitHub.
**Non-Goals:** `cmd/ateam/main.go` and the one `case "gate"` line; `internal/state` forge detection off Actions; the gate path list; #455–#457, #467.

## Decisions

### D1. Covering the merge check's CLI entry

- **A (recommended): move it into a new package `internal/review/gatecmd`** (`Run(root, args) int`, plus exported `Token` for `review check`). `internal/review/` already matches the regex, so none of the four path lists above changes, and the gate's own entry sits beside `gate.go`. Cost: about 120 lines moved plus `TestGateForgeSelection` and `TestRequiredChecks`; blast radius one new package and `cmd/ateam/review.go`. Leaves the dispatch line (and `main.go`) outside; code review stays their control. Adopter seam: none; adopters copy no Go code, and the CLI is unchanged.
- **B: add `cmd/ateam/review\.go` to the regex** and to the four path lists. Cost: one regex entry and four text edits. It also makes `compare`, `route`, `setup`, `check` and `whole` edits owner-gated, and a later move of the gate function to another `cmd/ateam` file escapes after the move commit.
- **C: move it into `internal/review` itself.** Blocked by the import cycle unless `DetectForge` and `ReadToken` move too; widens the change into `internal/state`.

### D2. Pinning `Gate files` as a required check

- **A (recommended): add it to both `ATEAM_REQUIRED_CHECKS` values** (`Required,Merge check,Gate files`; Gitea `…,Gate files / Gate files (pull_request)`), the twin test and the spec. Fails the merge check if the ruleset or branch protection drops it. Adopter seam: an adopter who copies the workflow without a `Gate files` rule gets a named failure (`no rule in force on main requires Gate files`); the env value is theirs to edit.
- **B: make `Gate files` part of the gate's built-in default.** Breaks every adopter without the workflow, with no opt-out short of setting the env.

### D3. Rerunning `Gate files` on a retarget

- **A (recommended): add `edited` to the GitHub `pull_request` types**, as the Gitea twin has. Also reruns on title or body edits (one 5-minute job, same verdict at the same head); the draft guard and `cancel-in-progress` are unchanged, so a draft edit stays under the skipped name.
- **B: leave it and name retargeting as review's catch.** No cost, but the stacked-PR bypass stays.

### D4. Spec shape

- **A (recommended): MODIFIED *Merge gate and CI workflow enforcement*** (the trigger list, an AND that the CLI entry lives under `internal/review/`, the Gitea twin line, and #503's adapter path) **and *Merge check runs on pull-request state events*** (the pinned value). Requirement bodies unchanged, so each stays under 500 characters; the delta is rebuilt from `main` after every catch-up merge.
- **B: ADDED Requirement *Gate-file coverage*.** Smaller delta, but leaves the old scenarios stating the pre-change trigger and pinned value, so the spec contradicts itself.

## Risks / Trade-offs

- The Gitea test repository's branch protection must list `Gate files / Gate files (pull_request)`; protocol § 4 says it does, not read this session. If it does not, the Gitea merge check fails there with a line naming it, which is the intended signal.
- This PR's own `Merge check` runs the base binary with this PR's `merge-check.yml` env (workflows come from the pull request tree on `pull_request`), so it is judged with `Gate files` pinned; the live ruleset already requires it.
- Gate-file PR: `Gate files` stays red until the owner's approval on the final head, asked last.

## Migration Plan

None; the CLI and its output are unchanged.

## Open Questions

None for the owner beyond approving D1–D4 (approving accepts the recommended options unless you name another).
