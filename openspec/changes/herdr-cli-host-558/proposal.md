# Proposal: herdr-cli-host-558
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:712a67f12647

## Track

`design`: it adds the gate file `.agents/hosts/herdr-cli.toml`, adds a `harness` Requirement, and touches two capabilities (`harness`, `model-review`). See `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **ateam recognises the herdr terminal multiplexer as its own host, beside the herdr app** (D1). Inside a herdr pane, a review request finds the host and the pane to report back to with nothing set by hand. When a herdr pane runs inside an app terminal, the pane wins, because it is the one the agent actually sits in.
- **A reviewer under the multiplexer is started the way it was before the app retarget: split a pane, start the agent, then send it the task** (D2). That is the multiplexer's only way to start an agent with a task. The app's launch is unchanged.
- **The writer lease names the herdr pane again, next to the app terminal** (D3). Pickup's warning says which pane holds the lease, and a handoff from that pane releases its own lease even when no session id is known. Inside a pane only the pane counts as you, so two panes in the same app terminal never release or hide each other's lease.
- **A codex reviewer is refused under the multiplexer too while codex has not trusted the checkout's hooks** (D4). The trust dialog would otherwise swallow its task, which is how that problem was first found.
- **The live check uses the herdr release binary from GitHub, checked against herdr's published sha256, kept out of your PATH, and only once you say yes in the developer session** (D5). This Mac is Apple silicon, so the Intel build is checked by digest only, not run.

## Why

#558: the herdr app is Apple-silicon only on macOS, so the owner's Intel Mac mini can run only the herdr CLI (latest v0.9.5). Since #551 that machine falls back to the plain `cli` host: `review request` prints launch steps and no notify reaches another pane. The owner decided on 2026-12-02 to restore the CLI as a second host.

## What Changes

1. `detectHost` selects `herdr-cli` from `HERDR_ENV=1` plus `HERDR_PANE_ID`, ahead of `HC_TERMINAL_ID`; `return_to` is the pane id.
2. New `.agents/hosts/herdr-cli.toml`, recovered from `24ea536^:.agents/hosts/herdr.toml`.
3. Writer lease records `herdr_pane_id` again (only under `HERDR_ENV=1`); the three caller checks match the caller's innermost identity (pane, else hc terminal), and an hc terminal never matches a lease recorded from a pane.
4. The codex-trust refusal covers both herdr hosts.
5. Docs: `docs/adoption.md` (dependency row, herdr section, host table, manifest paragraph), pickup, coordinate and review-pr skills with their templates, `docs/hook-flow.md`; spec deltas.

## Scope & Non-Goals

- **In-bounds:** the files named in `design.md` § Context and `tasks.md`.
- **Non-goals:** the 0.9.5 plugin (`.agents/herdr/`, toasts, popups); `herdr_workspace_id`; `herdr worktree create` claim text; agy under the CLI (#539 covers the app); coordinator launch recipes beyond naming both hosts (#541); `.agents/hosts/herdr.toml`.

## Definition of Done

- Tests: `HERDR_ENV=1`+`HERDR_PANE_ID` selects `herdr-cli` with that `return_to`, also when `HC_TERMINAL_ID` is set; `HERDR_ENV=1` without a pane id stays `cli`; `HC_TERMINAL_ID` alone stays `herdr`; the lease records, matches and prints the herdr pane; the shipped `herdr-cli.toml` expands `herdr pane split`, `--env ATEAM_ROLE=review`, `herdr agent start`, `herdr agent prompt`, `--from <new pane id>`, and notify `herdr agent prompt {return_to}`; codex-untrusted refusal under `herdr-cli`. `task mutate:check` `detection` on detection order and lease matching.
- With the owner's yes: one live smoke run under herdr 0.9.5 (aarch64), its sha256 recorded in the PR.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; the owner's `gate-change-approved` at the final head; change archived per the Close rule.
