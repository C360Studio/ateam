# Proposal: gates-panel-741
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:6c3319de411b

## Track

`design`: the change adds a spec Requirement (protocol § 2 step 1). `design.md` holds the inventory and options.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **The board works out the gate list from what it already loads** (recommended (a)). The server adds only the three facts it does not send today: which gate files each worktree's branch changes, which head the newest gate-file approval names, and the judge rulings it reads. The board turns those, the cards and each worktree's proposals into one list. (b) The server builds the finished list, which moves the rules into Go and adds a payload field the board alone reads.
- **The Gates panel sits under Current Ops, always visible** (recommended (a)). It reads "Nothing is waiting on you." when empty. (b) A fourth tab beside Board, Table and OpenSpec, which you have to open to notice a gate.
- **A gate-file yes is judged from git and the forge, not from a handoff** (recommended (a)). For each pull request with a local worktree, the server compares the head the forge reports (not unpushed local commits) with the default branch, counts both sides of a rename, and matches the paths against the list in your repository's own gate-files script. The row clears exactly when that script would pass: the label is on and the newest approval comment names the live head as the script reads it (an abbreviated or uppercase sha counts; a line buried in another comment does not). When the script, the head or the comparison is unavailable, the panel says gate files were not checked rather than showing none. (b) Copy the list into Go, which an adopter who edits their script would not see. (c) Read it from the developer's `blocked` handoff, which is agent prose.
- **A developer question is a handoff whose goal opens with `question`** (recommended (a)), as the developer contract already requires, with the handoff text shown only in a box headed agent-written. (b) Also list every `blocked` handoff, which shows owner-owed actions too but repeats the gate-file row.
- **A judge ruling is a comment whose first line starts `Question:` and that has a `Ruling:` line** (recommended (a)). Today's judges already write that shape; one sentence in the judge contract makes it binding. The panel lists the newest ten the last sync read, which covers open issues and open pull requests with a local worktree, and says so. (b) The same shape without the contract sentence, so a judge may drift from it. (c) Also read closed items' comments, which costs more forge calls on every sync.
- **Nothing on the panel changes state.** Every row is a link; the OpenSpec tab's Approve button stays where it is.

## Why

#741 (milestone v0.6.0, "a PM view of runs, gates and rulings"): a coordinator gathers owner gates by hand from proposals, PR comments and labels, and the owner reads them in chat. The board already holds most of the facts (cards with labels and review rejections, each worktree's handoffs, each worktree's changes with their digest) but shows none of them as gates.

## What Changes

1. `internal/state`: each worktree session gains the gate files its branch changes; each PR card gains the head its newest `gate-change-approved:` comment names; PR and issue cards gain the judge rulings sync reads.
2. `ui/src/lib/board.ts` and a new `GatesPanel.svelte` under Current Ops: the gate list and recent rulings, read-only.
3. `.agents/contracts/judge.md`: one sentence fixing the ruling comment's `Question:` first line and `Ruling:` line.
4. A new harness Requirement with scenarios for each gate kind, the rulings list and the empty state.

## Scope & Non-Goals

- **In-bounds:** the files above, their tests, `ui/e2e/` and this change. No gate file changes.
- **Non-goals:** any write from the panel; new endpoints; reading closed items' comments; changing how the coordinator gathers gates; the `/runs` view.

## Definition of Done

- `task verify`, `task ui:e2e` and `ateam doctor --check` green.
- Go tests for gate files, the approval head and ruling recognition; a Vitest test over one fixture holding every gate kind and a ruling; a Playwright journey showing the panel with no write control; all citing the new Requirement; mutation evidence per protocol § 3.
