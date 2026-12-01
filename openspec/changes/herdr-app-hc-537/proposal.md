# Proposal: herdr-app-hc-537
Approved-by: Coby Leuschke (2026-12-01) sha256:f641e45bf9fa

## Track

`design`: it touches the gate file `.agents/hosts/herdr.toml`, two capabilities (`harness`, `model-review`), and exported surface (`ateam state herdr` is removed, `ateam state writer --json` renames a field). See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **ateam recognises the herdr app from the terminal it runs in, and keeps calling the host herdr** (D1). Inside the app, a review request finds the host and where to send the review back with nothing set by hand. Under the old herdr multiplexer ateam no longer recognises the host and prints the review prompt for you to pass on.
- **A reviewer is started with one call that carries its first task, under a terminal name chosen up front** (D2). The reviewer reports back to that name, a second review of the same pull request no longer collides with the first one's terminal, and codex reviewers run the way the app requires. A reviewer still running when the session that asked for it ends is ended with it.
- **The writer lease names the app's terminal under a new field, and stops recording a workspace** (D3). Pickup's warning says which terminal holds the lease. A script that reads the old pane field from the writer status output must read the new one.
- **The old herdr plugin (toasts and pickup and spec-queue popups) is removed, not ported** (D4). Its command goes away; pickup and the spec queue stay available as ordinary commands.
- **Inside the herdr app you claim work with a plain git worktree** (D5). The instruction to use herdr's own worktree command goes, since the app puts its worktrees outside the repository's worktree folder.

## Why

#537: inside the herdr app (`hc` 0.1.23) there is no `herdr` binary and no `HERDR_*` variable, so host detection, `return_to`, the launch manifest, notify and the writer-lease identity all fail today. The adopter decided on #537 to drop herdr 0.9.5 support.

## What Changes

1. `detectHost` reads `HC_TERMINAL_ID`; `.agents/hosts/herdr.toml` is rewritten for `hc run` / `hc send`.
2. Writer lease: `hc_terminal_id` replaces `herdr_pane_id` / `herdr_workspace_id`.
3. `ateam state herdr`, `cmd/ateam/herdr*.go` and `.agents/herdr/` are deleted.
4. Protocol, pickup and coordinate skills (and their templates), adoption, hook-flow and README text follow; spec deltas for both capabilities.

## Scope & Non-Goals

- **In-bounds:** the files named in `design.md` § Context and `tasks.md`.
- **Non-goals:** `agy` launches (#539); coordinator launch recipes beyond replacing the stale herdr phrase (#541); an hc template or `{nonce}` placeholder; `AGENTS.md`; `resolveAgentFromEnv` / `ResolveEnvSessionID` (PR #550); `codexHookTrust` (PR #546).

## Definition of Done

- Tests: `HC_TERMINAL_ID` selects host `herdr` with that `return_to`, `T3CODE_THREAD_ID` and `ATEAM_HOST` still win, `HERDR_ENV=1` alone is `cli`; the lease records, matches and prints the hc terminal and ignores `HERDR_*`; the shipped manifest's expanded tool holds `hc run --bg`, `env ATEAM_ROLE=review`, codex `--no-daemon`, and `--from review-pr-42-`; notify runs `hc send <return_to> <message>`. `task mutate:check` `detection` on detection and lease matching.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; the owner's `gate-change-approved` at the final head; change archived per the Close rule.
