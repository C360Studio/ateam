# Design: review-launch-327

## Context

Opened in this session at `origin/main` 4fd2db1:

- `cmd/ateam/reviewlaunch.go:159` `reviewRequest` builds a `launchSpec` (`:126-142`) and returns through `encodeSpec` (`:308`); no call writes state. A launch command runs at `:261-268` (`spec.Launch = "executed"` at `:266`); under `review_launch: agent` with only a tool it ends `"printed"` (`:262`). A same-session re-review returns at `:237-239` after `rereview` (`:325`) runs the notify command (`:353`).
- `.agents/hosts/herdr.toml`, `herdr-cli.toml`, `enjoy.toml` all define `[launch] tool` only, so every shipped host's launch is text the agent follows after ateam exits; the reviewer's terminal name (`review-pr-{pr}-<S>`) is chosen by the agent, never returned to ateam.
- `internal/state/state.go:646` `State`; `:1839` `Update` loads and saves `.ateam/state.json` under `.ateam/state.lock`. Each worktree keeps its own cache (`CacheFilePath(root)`, `:1435`).
- `internal/state/state.go:3573` `writePickupWorktrees` (rejected D5(a)'s site) prints each worktree line with `worktreeReviewSuffix` (`:3623`, the cached record, `harness` Requirement *Review record in the forge cache and pickup*) and its handoff lines from `readWorktreeHandoffSlots` (`:3727`), which already reads every other worktree's `state.json`.
- `internal/hook/hook.go:177` session-start prints `BuildPickupSummary` (`state.go:3327`, which calls `writePickupWorktrees` at `:3394`), so the new line runs inside the `<10ms` hook budget.
- `cmd/ateam/reviewlaunch.go:405` `cachedCard` reads a PR's card from the requester's cache by forge and number.

## Goals / Non-Goals

Goals: a request ateam handed to a host stays visible in pickup, with the reviewer run it chose, until a record at that commit is cached. Non-goals: as in `proposal.md`.

## Decisions

### D1 Where the request is kept

- **(a) Recommended: the requester's `.ateam/state.json`**, one entry per forge and PR (`review_requests`), overwritten by the next request. Cost: one field, one `state.Update` call. Blast radius: local cache only. Forecloses: visibility from another machine.
- (b) A pending `ateam/review-request` commit status at the head. Cost: a forge write inside `review request` and a new `ateam/*` context to keep in step with the statuses `commitstatus.go` publishes. Visible across machines, but a network failure becomes a new failure mode of the launch path.
- (c) A file under the git common dir. Shared by worktrees without reading each cache, but a second runtime location beside `.ateam/`, against the team-settings rule that `.ateam/` is the runtime cache.
- Adopter seam: nothing to configure; a repository not under `review_launch: agent` never writes the field.

### D2 Which requests are recorded

- **(a) Recommended:** `launch` of `printed` or `executed`, and `rereview: same-session` once its notify was printed or sent. Not `--dry-run`, not `manual`, not a failed launch (exit 1) or refused one (exit 2).
- (b) Also `manual`. Records a request nobody may act on, so the pickup line would claim an outstanding review that was never started.

### D3 Reviewer identity

- **(a) Recommended:** record `return_to` and the requester's branch; record the reviewer session only for a same-session re-review (`--reviewer-session`). No manifest change.
- (b) Add a flag the agent calls after following the launch text to record the new pane or conversation id. Needs a change to all three `.agents/hosts/*.toml` (gate files, owner approval) and trusts the agent to call it. `// shortcut:` in the code names (b) as the upgrade when a host returns an id.

### D4 Write failure

- **(a) Recommended:** after an executed or printed launch, a failed `state.Update` prints `ateam review: request launched but not recorded: <err>` on stderr and keeps the exit code. The failure it prevents: exit 1 makes the agent retry and start a duplicate reviewer.
- (b) Exit 1. Visible to scripts, but a retry launches twice.

### D5 Pickup line (ruled D5(b), PR #749 comment 7534164015)

- (a) Under the PR's worktree line, compared with that worktree's head. Rejected: `reviewRequest` reads the head from the forge because the requester may sit on another commit (`cmd/ateam/reviewlaunch.go`, before `readPullBody`), so a PR with no local worktree (a coordinator printed a launch and died before any checkout existed) would be recorded and never shown, the failure #327 names.
- **(b) Chosen:** pickup and session-start print one `Review requests:` block holding the newest request per forge and PR, collected from the current and every other local worktree cache. Each line names the forge and PR, the requested commit, the reviewer run, the request age, the requesting branch and the launch disposition: `  - github #12 at abc1234, codex (gpt-6-astra, medium), 5m ago from claude/coordinator, launch printed`. Visibility needs no local worktree for the PR. A request is suppressed when the cached PR card's review record names its commit (`SameCommitSHA`, as the record line uses) or the cached card is `done`; an absent card is not completion, so the request still shows. The worktree caches come from the read the handoff lines already make; no network lookup.
- Adopter seam: nothing to configure; the block is absent when no request is recorded.

## Risks / Trade-offs

- A requester whose checkout was removed takes its requests with it; pickup then shows nothing, as today.
- Decoding `review_requests` from each worktree cache adds work inside the session-start budget; implementation reuses the single read per worktree and `ateam doctor` latency is rechecked.
- A request for a PR whose card no sync cached stays listed until a record or done card is cached; a stale line is preferred over hiding an outstanding review.

## Migration Plan

None: an absent field reads as no requests; older binaries ignore the field.

## Open Questions

None open; each decision above carries its recommended option.
