# Design: dogfood-friction-547

## Context

Opened at `9a9d871` in this run. #547 lists nine items (body 1–4, comments 5–9).

- **1. Handoff comment per run.** `cmd/ateam/main.go:353` defines `--no-post`; `:400-405` posts through `state.PostPRHandoffComment`. `internal/state/forge.go:1009-1017` `newestHandoffMatches` skips a post only when the newest handoff comment's body is identical, so a corrected handoff posts a second comment. `forge.go:268-272` `forgeComment` keeps body and URL, no id; `internal/state/state.go:521-536` `FormatFiveFieldPrompt` writes no slot or head into the body. `.agents/skills/handoff/SKILL.md:22` says only "The CLI posts unless given `--no-post`."
- **2. Worktree upstream.** `.agents/protocol.md:32-33` (Claim) names no command. `.agents/skills/coordinate/SKILL.md:10` says "create it from `main`"; `.agents/skills/pickup/SKILL.md:27` says "Claim new work with `git worktree add`". `git worktree add -b <b> <path> origin/main` sets `origin/main` as upstream (git's `branch.autoSetupMerge` default); under `push.default=simple` (git's default; unset here) a bare `git push` is refused rather than sent to `main`, but `status`, `pull` and ahead counts track `main`.
- **3. Main's writer lease.** `internal/hook/hook.go:170-172` writes the lease on session-start in whatever checkout the session starts in; `:122-126` `refreshWriterLease` refreshes it on before-prompt (`:186`) and turn-end (`:309`). The coordinator starts in the main checkout and moves (`coordinate/SKILL.md:10`); developers are launched with `hc run ... --cwd <repository root>` (`coordinate/SKILL.md:18`), so they start there too. This run, launched that way, holds its lease on `main` (pickup from `main` at the start of this run). `internal/state/writerstatus.go:46-67`: a lease with a live PID stays live within the 10-minute TTL (`state.go:728`) and "unknown" past it, so `CompetingWriter` (`writerstatus.go:88`) warns every later session in main. `internal/state/checkout.go:75-89` `CallerLeaseCheckouts` then finds the caller's lease in two checkouts, and `internal/mcpserver/server.go:313-325` `leaseElsewhere` returns "" for more than one, so #534's "your lease is in another checkout" warning goes silent. Precedent: `hook.go:107-109` and the *Read-only review session writes no writer lease* Requirement (`openspec/specs/harness/spec.md:1140`) already skip the lease for one class of session. `internal/state/settings.go:176-179` `IsDefaultBranch` honours `default_branch` from `.agents/ateam.json`.
- **4. Installed binary older than HEAD.** Expected on an owner machine; the issue records it for completeness. No change.
- **5. `test:spec` in a fresh worktree.** `internal/testspec/check.go:139-149` runs `node` and on failure says only "requires node and ui/node_modules/typescript". `Taskfile.yml:74-78` `test:spec` has no install step; `:100-104` `ui:install` runs `npm install`.
- **6. herdr CLI and `HERDR_ENV`.** #537 (PR #551) and #558 (PR #561, `e9b15dd`) shipped both hosts; `pickup/SKILL.md:27` documents `HERDR_ENV=1`. No change.
- **7. "blocked" counts as BLOCKED.** `internal/state/openspec.go:222` `holdWordRe` matches `hold|blocked|blocking` anywhere in an open task's first line; `:249` returns BLOCKED; `:332-335` drops it only when the task also has a `Hold:` line. `.agents/protocol.md:18` defines BLOCKED as "for `Hold:`". HALT and RED words are intended: the conformance fixture `internal/state/openspec_test.go:30-35` (`halt:` mid-line, `RED —`) expects them.
- **8. `gate-files.sh` false ok right after a push.** `scripts/gate-files.sh:76-102` reads `pulls/<n>` and `pulls/<n>/files` and checks they agree (`:97`), not that they describe the head just pushed. It is a gate file (`:24`).
- **9. `gh pr checks` exit 8.** `.agents/contracts/developer.md:11` (= `internal/bootstrap/review.go` developer contract) prescribes `gh pr checks <n> --watch --required`; `gh` exits 8 when checks are pending, which a script reads as failure. `.agents/skills/coordinate/SKILL.md:22` (= `templates.go:417`) reads the same command.

## Goals / Non-Goals

**Goals:** a corrected handoff has one documented path; a claimed branch never tracks `main`; a session that starts in the main checkout leaves no lease there; a fresh worktree's `test:spec` failure names its fix; "blocked" in task prose is not a hold; exit 8 is read as pending.

**Non-goals:** items 4 and 6 (no change); item 8 (split into its own issue, Open Question 1); a new CLI command; editing PR comments; existing worktrees' upstreams (each owner runs `git branch --unset-upstream` once).

## Decisions

**D1. Correcting a handoff (item 1).** (a) *Recommended:* document it. The handoff skill and the developer contract say a correction reruns `ateam state handoff`, which posts a new comment; the newest handoff comment and the local record are what pickup and the coordinator read, so the older one is history, not a conflict; `--no-post` is for a local-only checkpoint, never a correction, because the PR would keep the wrong text. Cost: one sentence in two files and their templates. Forecloses nothing. (b) Edit the previous comment in place when it is the PR's newest comment: needs comment ids in `forgeComment`, a PATCH path on each forge and tests; the body carries no slot or head (`state.go:521-536`), so a `claimed` then `ready` handoff with nothing between would overwrite the claim's record. *Adopter seam:* text only; doing nothing keeps duplicate comments, which are noise, not wrong.

**D2. Claim command (item 2).** (a) *Recommended:* protocol Claim names `git worktree add --no-track -b <agent>/<topic> .worktrees/<agent>-<topic> origin/<default branch>` and `git push -u origin <agent>/<topic>` at the first push; the coordinate and pickup skills point at it. (b) Only `push -u` at the first push: the branch tracks `main` until then. (c) An `ateam` claim command: new surface for one flag. *Adopter seam:* protocol text, shipped by `ateam init`; doing nothing keeps the current behaviour, which `push.default=simple` already stops from pushing to `main`.

**D3. No writer lease on the default branch (item 3).** (a) *Recommended:* the hook writes and refreshes no lease while the checkout is on the default branch (`IsDefaultBranch`), on session-start, before-prompt and turn-end, beside the `ATEAM_ROLE=review` skip. A session that starts in main and moves takes its lease in its worktree on the next prompt; #534's routing sees one lease again. Cost: one condition in `hook.go`, tests, one spec Requirement. Forecloses: the different-writer warning between two sessions both writing in the main checkout, which the Claim gate already forbids; a lease written there before the upgrade stays until its PID exits. (b) A `ateam state release` command the coordinate skill and the developer launch run after moving: new CLI surface, every role must remember it, and an older lease still breaks #534's routing when one forgets. (c) Do nothing: every developer start keeps warning. *Adopter seam:* an adopter whose agents work directly on `main` loses that warning; `default_branch` in `.agents/ateam.json` decides which branch counts.

**D4. `test:spec` without `ui/node_modules` (item 5).** (a) *Recommended:* before running `node`, check that `ui/node_modules/typescript` exists and fail with `run npm ci in ui/ (or task ui:install)`. Cost: a stat and a test. (b) `test:spec` depends on `ui:install`: `npm install` on every run (network, slower, may rewrite the lockfile). *Adopter seam:* only the message changes.

**D5. BLOCKED only from `Hold:` (item 7).** (a) *Recommended:* drop `holdWordRe`; an open task is BLOCKED only through a `Hold:` line (`holdMarker`, `openspec.go:362-374`). HALT, RED, WONTDO and OPEN-Q words stay, as the conformance fixture expects. (b) Also require HALT and RED as a leading token: breaks `openspec_test.go:30-35`, a behaviour no report asked to change. *Adopter seam:* a tasks.md that relied on prose "blocked" loses that caveat; `Hold:` is the documented marker.

**D6. `gh pr checks` exit 8 (item 9).** (a) *Recommended:* `developer.md:11` and the coordinate skill's ready check say exit 8 means a check is still pending, not failed. (b) Nothing: the wait already ends when checks finish. *Adopter seam:* contract text only.

**Spec placement:** two ADDED Requirements in `harness`, *Default-branch checkout writes no writer lease* (D3) and *BLOCKED caveat comes only from a Hold line* (D5), leaving the existing ones unrestated. D1, D2, D4, D6 are text and messages with shipped-text tests.

## Risks / Trade-offs

- D3 drops main's different-writer warning for sessions that do write on main; the protocol already forbids it, and #534's routing warning is what matters to a session that moved.
- D3 relies on the cached branch the hook reads (`state.ReadFastGitHead`); a detached main checkout is not the default branch and keeps today's lease.

## Migration Plan

One PR. Existing branches tracking `origin/main` are fixed by their owners with `git branch --unset-upstream`; stale main leases age out when their sessions exit.

## Open Questions

1. **Split item 8 into its own issue? Decided: yes** (judge ruling on PR #590, https://github.com/C360Studio/ateam/pull/590#issuecomment-7358573874, under hold-my-beer). Its fix edits a gate file (`scripts/gate-files.sh`), so it goes through the owner's gate approval in its own change; D1–D6 stay here. The new issue keeps the post-push reproduction and requires evidence that a stale file list cannot report success for the revision being judged; printing the head SHA alone is diagnostic, not a fix. Task 2.7 files and links it before #547 closes.
