# Proposal: sessions-panel-273
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:0351bf68edb5

## Track

`design`: the change adds a spec Requirement (protocol § 2 step 1). `design.md` holds the inventory and options.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The server works out each worktree's session facts, the board only shows them** (recommended (a)). When the board loads, the server reads every worktree's own writer lease and handoffs, judges staleness and the prune verdict with the same code `ateam state pickup` uses, and sends them as one new list. (b) Store the facts on each worktree in the cache file, which grows the file every session reads. (c) Have the board parse the pickup text, which breaks whenever that wording changes.
- **The facts go into the existing Current Ops panel, not a second list** (recommended (a)). Each worktree row gains its lease, its prune verdict with the command to run, and a box headed as agent-written text. Everything an agent wrote in a handoff (goal, addresses, constraints, and any PR number found in them) appears only in that box; the row's title and PR badge come from git and the forge alone, so a handoff can no longer put words or a PR link in the board's own voice. (b) A separate Sessions panel listing the same worktrees again, so you read two lists that can drift.
- **The prune verdict is judged for the worktree's own agent, from the board's checkout** (recommended (a)). A `claude/…` row shows a cached, advisory verdict for that agent as seen from the checkout the board has selected, names that checkout, and shows `ateam state prune --agent claude --dry-run` to run there. Prune run from another session can answer differently; its fresh dry run is the one that counts. (b) Judge every row as the agent running the board, so every other agent's row only ever says it belongs to someone else.
- **Every verdict names what produced it.** "Stale" handoffs say why (branch moved, PR closed), "prune candidate" names the forge cache age it rests on, and the lease says whether its process was found exited on this machine or was recorded on another machine, where an expired lease is never shown as a process that exited. Nothing on the panel can be clicked to change state.

## Why

#273 (HAAG E5, R5, E2): the owner can inspect or recover sessions only with `ateam state pickup` and `ateam state prune`. The board already shows the selected checkout's handoff (#473), but `/api/state` carries no other worktree's handoffs, no writer lease per worktree and no prune verdict, so linked worktrees read `no handoff recorded` while pickup shows their handoff.

## What Changes

1. `internal/state`: one exported function returning per-worktree session facts from the helpers pickup and prune already use; `internal/web`: a `sessions` list added to the dashboard payload (existing fields unchanged).
2. `ui/src/lib/board.ts` and `+page.svelte`: Current Ops rows show lease, prune verdict and command, and an agent-written handoff region; the table header "Agent Claim" becomes "Claimed by".
3. A new harness Requirement with scenarios for the lease, stale handoff, prune candidate and agent-text region.

## Scope & Non-Goals

- **In-bounds:** the files above, their tests and this change.
- **Non-goals:** any write (no prune button, lease release or approval: that is #181); new endpoints; changes to pickup's text; the `/runs` mobile view.

## Definition of Done

- `task verify` and `ateam doctor --check` green.
- A Go test and a Vitest test over one fixture with a live lease, a stale handoff and a prune candidate assert the labels and the separate agent-text region, citing the new Requirement; mutation evidence per protocol § 3.
- The HAAG walkthrough record re-checks E5 and R5 against the panel (noted in the PR).
