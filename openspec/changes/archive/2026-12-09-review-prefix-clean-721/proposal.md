# Proposal: review-prefix-clean-721
Approved-by: Coby Leuschke (2026-12-09) sha256:9a080c48a3ec

## Track

`design`: both fixes add a command-line flag adopting repositories can call (exported surface), and the second touches gate files (`internal/review/gatecmd/`), a protocol § 2 Clarify trigger. See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The notify command a reviewer is handed names its host as a flag** (D1). Every reviewer finish line ateam prints changes from a leading host variable to a host option after the command, so a tool that auto-approves commands by their first word stops prompting on it. The host variable keeps working for anyone who sets it by hand; the option wins when both are given.
- **The merge check takes its required checks as an option, not a policy entry** (D2). A repository whose required check is not named `Required` runs the merge check with a required-checks option instead of a leading variable. Nothing is added to the committed review policy; the variable keeps working, and the option wins when both are given. A team that wants the list committed keeps it in its CI workflow, as today.
- **An empty required-checks option is refused** (D3). Passing the option with nothing in it stops with a usage error instead of quietly falling back to `Required`, so a typo cannot loosen which checks the gate demands.
- **Upgrade both sides together** (D4). A reviewer whose ateam is older than the requester's will not know the new host option and its finish line fails with an unknown-flag error. The release notes say so; no compatibility shim is added.

## Why

#721 (split from #719 on 2026-12-08): under prefix-based auto-approval (`Bash(scripts/ateam *)`, agy's `command(ateam)`), a command starting with `VAR=value` no longer matches its prefix and prompts every time. ateam itself prints one such command (the reviewer's notify line) and requires another (`ATEAM_REQUIRED_CHECKS=… ateam review gate` for a repository whose check is not named `Required`). Seen on Antigravity in Enjoy, where every ateam action goes through the shell.

## What Changes

1. `cmd/ateam/reviewlaunch.go`: `review notify --host <host>`; `notifyCommand` prints `<ateam> review notify --host <host>`.
2. `internal/review/gatecmd/gatecmd.go`: `review gate --required-checks <list>` (gate file).
3. Docs: `docs/hosts.md`, `docs/adoption.md` (the `{notify}` expansion, `ateam_command` row, the required-checks row and the gate usage line).
4. Spec deltas: `model-review` *Reviewer notify commands name the host* modified; `harness` gains *Merge check required-checks option*.

## Scope & Non-Goals

- **In-bounds:** the two Go files above, their tests, the docs and spec deltas listed.
- **Non-goals:** a `review-policy.json` field for required checks; changing `merge-check.yml` (it keeps `ATEAM_REQUIRED_CHECKS`, since CI builds the base binary); a `--host` on `review request`; removing `ATEAM_HOST` or `ATEAM_REQUIRED_CHECKS`; editing host manifests (they use `{notify}` and pick the change up).

## Definition of Done

- Table tests cover flag-over-env precedence, invalid host names, `--required-checks` in both `--flag value` and `--flag=value` forms, the empty value, and a missing value; non-destructive mutation checks give `detection` on each precedence branch.
- `task verify` and `ateam doctor --check` green; the owner's `gate-change-approved` at the live head; change archived per the Close rule.
