# Design: gate-event-head-593

## Context

Read this session at `17fb68e`:

- `scripts/gate-files.sh:76-102` — reads `pulls/<n>` and `pulls/<n>/files`, checks the list length equals `changed_files` (`:97`), and prints `ok: ... touches no gate file` (`:103`). The head sha is read only on the approval path (`:115`), never compared on the no-gate-file path.
- `scripts/gate-files.sh:33-46` — `retry` with waits `5 15 40` (`ATEAM_GATE_RETRY_WAITS` for tests).
- `internal/review/gate.go:374-388` (`awaiting`) and `:412-424` (`review`) — the same length check, then "documents only" passes; `pull.Head` is used only later (`:396`, `:430`).
- `internal/review/gate.go:712` — the commit list *is* checked against `pull.Head`; the file list never is. `:761` `gateCommitAllowed(detail, files)` judges later commits against that file list.
- `internal/review/gate.go:179-201` — `gateRetryWaits` and `gateRetry`, the Go twin of the script's waits.
- `internal/review/gatecmd/gatecmd.go:47-57` — parses only `--awaiting` and the PR number; builds `GateOptions` with no head.
- `.github/workflows/gate-files.yml:42-46`, `.gitea/workflows/gate-files.yml:40-45` — `run: scripts/gate-files.sh "$PR_NUMBER"`; `cancel-in-progress: true` on GitHub.
- `.github/workflows/merge-check.yml:16-18` — `cancel-in-progress: false`, so an older run can finish after a newer push; `:64` probe and `:110` check pass only `$PR_NUMBER`. Gitea twin `:61`, `:110`.
- `.github/workflows/merge-check.yml:43-51`, `:91-100` — both jobs build `ateam` from `pull_request.base.sha` but run the PR's own workflow. At `c03eb74`, passing `--head` from the workflow made the base binary read `--head` as the PR number (run 47126518786: `pull request number '--head' is not a positive integer`), so the change could never pass its own `Merge check`.
- `internal/review/gatecmd/gatecmd.go:28,56` — already reads `GITHUB_ACTIONS` and `GITHUB_EVENT_NAME`; both Actions hosts also set `GITHUB_EVENT_PATH` to the event payload, which carries `pull_request.head.sha`.
- `.agents/contracts/developer.md` (last paragraph) and `internal/bootstrap/review.go:37` — tell a developer to quote the line `scripts/gate-files.sh <pr>` printed.
- `internal/bootstrap/gatefiles_test.go:13-200` — fake `gh` fixture for the script; `internal/review/gate_test.go:212`, `:407` — GitHub and Gitea fakes carry `head.sha`.
- `openspec/specs/harness/spec.md:496` (merge gate) and `:1636` (retries). PR #626 modifies `:496`.

## Goals / Non-Goals

Goal: a gate run started for head H never reports pass for a forge view of another head. Non-goal: proving the file list was computed for H when the PR already reports head H (no forge states that; see Risks).

## Decisions

**D1. What binds a verdict to a head.**
- A (recommended; the owner's 2026-12-03 note on #593): bind to the event's `pull_request.head.sha`; the script and the gate read the PR and exit 2 when its `head.sha` differs. How each gets the head is D5. Cost: one compare in each place, a script argument, two workflow lines. Blast radius: every gate run in CI; hand runs without a head unchanged. Forecloses nothing.
- B: A plus a file list the forge binds to two shas (`compare/<base>...<head>`). Cost: a second listing per forge with its own limits (GitHub's compare returns at most 300 files, so larger PRs would exit 2), more fakes. Closes the residual below; recommend only if it is ever seen.
- C: reread until two consecutive reads agree, with no event head. Two stale reads still agree; the issue rules it out.
- Adopter seam: `ateam init` installs neither script nor workflow (docs/adoption.md:161); an adopter's `ateam review gate <n>` under Actions on a pull-request event becomes pinned to the event head with no workflow edit (D5), and outside Actions sees no change. Doing nothing leaves the false pass.

**D2. On a mismatch.**
- A (recommended): reread the PR on the existing waits (5, 15, 40 s) while it differs, then exit 2 naming both shas. A forge lagging a push catches up; a run overtaken by a newer push ends unavailable. Cost: up to a minute on a lagging push.
- B: exit 2 at once. Every lagging push leaves a red `Gate files` (a push carries no later event to rerun it) until someone reruns it.

**D3. Hand runs of `gate-files.sh`.** The observed failure (#547) was a hand run.
- A (recommended): optional second argument; the developer contract says `scripts/gate-files.sh <pr> <pushed sha>` and quote the line; every verdict line names the head judged (`at <sha>`). Cost: contract and template text, `coordinator_test.go` strings.
- B: script only; a hand run names its head and the contract is unchanged. Diagnostic only, which the issue says is not a fix.
- `task merge:check -- <n>` by hand keeps no head (it judges the live head and says which).

**D4. Spec.**
- A (recommended): ADD *Gate verdicts are bound to the event head* in `harness`; tests cite it. Avoids PR #626's MODIFIED merge-gate Requirement.
- B: MODIFY *Merge gate and CI workflow enforcement*: merge conflict with #626, and the Requirement is already long.

**D5. How `ateam review gate` learns the event head.** Ruled A by the owner on PR #628 after `c03eb74` showed a flag cannot work (Context).
- A (ruled): under Actions, on `pull_request` or `pull_request_target`, the gate reads `pull_request.head.sha` from the JSON at `GITHUB_EVENT_PATH`; an unset path, unreadable file, or head that is not 40 lowercase hex exits 2. No flag, no `merge-check.yml` or `merge-check.sh` edit. The base binary ignores the payload, so this PR's own check runs as today. A workflow cannot drop the head. Cost: a file read and its tests in `gatecmd`.
- B: the workflows set an env var the gate reads; the base binary ignores it too, but a workflow that drops it runs unpinned.
- C: two PRs (teach the flag, then wire it): two gate approvals and an unpinned window.
- `gate-files.sh` keeps its argument: it runs from the PR's own tree, so it has no base/head split.

## Risks / Trade-offs

- Residual (D1 A): if a forge reports the new `head.sha` while its file list still describes the old one, A does not see it. GitHub and Gitea document neither ordering; #547 did not show which read lagged.
- A rerun of an old workflow run now exits 2 when the PR moved on, which is the true result; the reviewer contract already says confirm `headSha` first.
- The `Merge check` job builds `ateam` from the base, so this PR's own merge check runs the old, unpinned code (D5); its own `Gate files` runs the new script.

## Migration Plan

None. Merge after PRs #626 and #627; merge `main` before asking for the gate approval.

## Open Questions

None beyond D1–D5; D5 is the owner's ruling on PR #628.
