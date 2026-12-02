# Proposal: archive-open-tasks-570
Approved-by: Coby Leuschke (2026-12-02) sha256:a08edda48a70
Judged-by: codex (gpt-6-astra, high) sha256:a08edda48a70

## Track

`quick`: it rewords one existing `harness` Requirement and adds a scenario (no new Requirement, one capability), adds no command, flag or exported surface (it reuses `spec-check --base`), and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Every open `- [ ]` task in a change the pull request archives fails `task spec:check`, the Close task included** (recommended). The archive commit then has to tick the Close task (`archive this change …, arm auto-merge on the coordinator's message`) even though arming and, on a gate-file PR, the owner's `gate-change-approved` come after it; those steps are already recorded by the handoff and the PR's state. A task that will not be done is marked `- [~]`. Of 200 archives on `main`, 11 keep an open task; the two newest (`herdr-cli-host-558`, `codex-launch-update-567`) left their Close task open this way, and #567 also left `1.1 Proposal and design approved` open, the same miss as #529. Other options: **(b)** exempt a task whose text says `Open at archive:` (two archives already write that), which adds a marker to learn and lets the Close task stay open; **(c)** warn without failing, which is what let #529's miss through.
- **Only a `tasks.md` the diff adds under `openspec/changes/archive/` is checked** (recommended). Archives already on the base, including the 11 above, are never re-checked, so upgrading ateam turns no adopting repository red. An edit to an old archive, as #553 made, is not checked either.
- **The check uses the same base as `design_paths`** (`--base`, else origin's default branch), and prints `archived tasks: not checked` when no base resolves, so a shallow clone does not fail.

## Why

#570, split from #543: closing #529 (PR #546, `d0425e5`), the archive commit left task 3.1 of `codex-trust-linked-worktrees-529` unticked. `git mv` staged the rename, and the tick made after it was never staged. `spec:check` and `spec:queue` both skip `archive/`, so nothing caught it until #553 (`36d91bd`) ticked it by hand.

## What Changes

1. `ateam state spec-check` lists the `tasks.md` files the diff from the merge base adds under `openspec/changes/archive/`, and exits 1 naming `<path>:<line>` for each open `- [ ]` task in them.
2. The `harness` Requirement *OpenSpec queue and stray Hold detection* says so, with a new scenario; `docs/daily-use.md` step 8 and the Close step of `.agents/protocol.md` § 2 say the archive commit ticks the change's tasks.

## Scope & Non-Goals

- **In-bounds:** `internal/state/designpaths.go`, its test, `cmd/ateam/main.go` (the `--base` help text), `docs/daily-use.md`, `.agents/protocol.md` § 2 step 5, this change's spec delta.
- **Non-goals:** re-checking or ticking the 11 existing archives, checking in-flight changes (their open tasks are the point), `spec:queue` output, and the MCP `spec_check` action's base (it already passes none and gets the default).

## Definition of Done

- A test builds a git repository with a base commit and a branch that archives a change, and requires exit 1 naming the line for an open `- [ ]`, exit 0 for all `- [x]` and for `- [~]`, exit 0 for an archive present at the base, and the `not checked` line with no base. `task mutate:check` reports `detection` with the failure removed.
- `task verify`, `ateam doctor --check` and `ateam bench --selftest` are green, and the change is archived per the Close rule.
