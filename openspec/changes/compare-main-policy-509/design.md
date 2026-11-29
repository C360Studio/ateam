# Design: compare-main-policy-509

Drafted by claude (claude-opus-5-5, high), following the read-only design skill, from #509. Line numbers are at `0242948`.

## Context

- `cmd/ateam/review.go:74-135` (`reviewCompare`): `:107` reads `filepath.Join(root, ".agents", "review-policy.json")` from the checkout; `:108-114` a missing file prints `compare: skipped: no policy` and exits 0; `:124` calls `policy.Compare`.
- `cmd/ateam/reviewlaunch.go:177-190` (`review request`): reads the same checkout file to pick eligible reviewers.
- `cmd/ateam/review.go:202` (`review route`) reads it too; routes are dormant in ateam (protocol § 4).
- `internal/review/gate.go:555`: the merge gate reads `opts.PolicyPath` with `os.ReadFile` and compares in-process (`:645-690`); it never runs the `compare` command. `.github/workflows/merge-check.yml:43-45,90-92` check out `github.event.pull_request.base.sha`, so CI judges by the base commit's policy.
- `internal/review/repository.go:35`: the dormant `review check` already reads `git show <base>:.agents/review-policy.json`, the same idea for a trusted baseline.
- `internal/state/wholereview.go:121-133` (`defaultBranchRefs`, unexported): `refs/remotes/origin/<b>` then `refs/heads/<b>`, `<b>` from `.agents/ateam.json` `default_branch` (`internal/state/settings.go:34`), else `main` then `master`.
- `.agents/contracts/judge.md:3` (generated from `internal/bootstrap/templates.go:380`): the prompt carries compare output; nothing says which policy it should come from.
- No Go code runs `git fetch` (`grep '"fetch"' internal cmd` is empty), so `ateam state sync` never refreshes `origin/main`.

## Goals / Non-Goals

- **Goals:** `compare` and `request` rank runs by the policy the merge check will read, and say which one they read.
- **Non-Goals:** changing the merge gate or `task merge:check`; `review route`; network access; gate files.

## Decisions

### D1. Which policy compare and request read

- **A (recommended): the default branch's committed file.** Try `defaultBranchRefs` in order; the first ref that resolves (`git rev-parse --verify --quiet <ref>^{commit}`) is the source, and `git show <ref>:.agents/review-policy.json` is the policy. A missing file at that ref is "no policy", as today. Only when no ref resolves (an unborn repo, a test fixture with no `main`) is the checkout's file read. Cost: one ~30-line reader in `cmd/ateam` shared by `compare` and `request`, plus exporting `defaultBranchRefs` (or a thin `state.DefaultBranchRefs`). Blast radius: two CLI commands. Forecloses checking a proposed policy with `compare` from its own branch; D2's note makes that visible.
- **B: keep the checkout's file; print a note when the default branch's differs.** Exit codes unchanged, but the judge in #509 would still get exit 1 and must find a `main` checkout to rerun. It fixes the confusion, not the wrong answer.
- **C: a `--policy-ref <ref>` flag, defaulting to the checkout.** Explicit, but every coordinator, judge and developer prompt must remember to pass it, and an adopter's pinned contract that omits it keeps the bug.
- **Adopter seam:** a repo whose default branch is not `main` or `master` must set `default_branch` in `.agents/ateam.json`, or compare falls back to the checkout's file and says so on its policy line. If they do nothing, behaviour is today's, now labelled.

### D2. What compare prints

- **A (recommended):** always one line `compare: policy: <ref> (<12-hex commit>)` or `compare: policy: working tree`; and, when both the ref's and the checkout's files exist and differ byte-wise, `compare: note: this checkout's .agents/review-policy.json differs from <ref>'s; ruling by <ref>'s, which the merge check reads`. Cost: two prints and one comparison. No code or script in the repository parses compare's output (`grep 'compare: '` finds only `cmd/ateam/review.go`), so a new line breaks nothing here; an adopter script that matches the whole output would see one more line.
- **B: print only on difference.** Quieter, but a judge cannot tell a fresh ruling from a stale ref.

### D3. Freshness

- **A (recommended): no fetch.** The policy line names the commit read, so a stale `origin/main` is visible. `compare` stays offline and fast.
- **B: `git fetch origin <default>` first.** Fresh, but a network call in a pure command, slow and failing offline; and fetching mutates refs other sessions share.

### D4. `review request`

- **A (recommended): read through the same reader.** The developer runs `request` from its claim branch, which is the stale case. No new output: `request` prints JSON, and its eligible list already follows the policy.
- **B: leave it; file a follow-up.** Smaller diff, but the same refusal resurfaces one step later.

### D5. Judge contract

- **A (recommended): one sentence** in `judge.md` and its template: compare rules by the default branch's policy and names it on its `compare: policy:` line; if the quoted output names anything else, rerun compare and rule by your own result, quoting it.
- **B: no contract change.** With D1, a current binary cannot disagree, but a quoted output from an older binary or a fallback still could, and #509 asked for the rule.

## Risks / Trade-offs

- A local `main` with unpushed policy commits is shadowed by `origin/main`, which is what the forge will judge by.
- A PR that edits the policy can no longer self-check its new table with `compare`; the note says so, and the PR's review and the gate-files approval are the control.

## Migration Plan

None. Output gains one line, and a stale branch now passes where `main` ranks the run.

## Open Questions

- **Owner ruling:** D1–D5 as recommended? Recommended: yes. The one I am least sure of is D4, which widens scope beyond the command #509 names; B is the narrower choice.
