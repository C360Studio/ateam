# Proposal: cleanup-skill-620
Approved-by:

## Track

`design`: `ateam init` ships a ninth canonical skill to every adopting repository (exported surface), and the change adds a spec Requirement. It touches no gate file, boot path or durability path. Detail and options: `design.md`.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Whose worktrees it clears** (recommended: every agent's, in your session only). Run by you, it lists and clears finished worktrees of Claude, Codex, Gemini and Antigravity runs alike, using the existing remover's safety checks unchanged. Run by an agent, it clears only that agent's own. The other option clears only the caller's own everywhere and lists the rest.
- **D2. How you approve removal** (recommended: one yes on the full preview). It first shows everything it would remove and everything it keeps with the reason, and removes only after one yes. It never asks item by item, and it never removes anything the preview kept. When your agent host refuses the removal command, it does not retry: it prints the exact command for you to run yourself.
- **D3. Worktrees only the override would remove** (recommended: shown separately, removed only on your named yes). A finished coordinator worktree, or one held by a session that has ended, is listed with what the override would add, and is removed only when your yes names that override.
- **D4. Ended agent sessions** (recommended: listed, never closed). It names each ended terminal or conversation from the records the runs left behind, so you can close it; it closes none itself. The other option teaches each host how to close sessions, which means editing protected host files.
- **D5. Who runs it** (recommended: you, when you choose). The coordinator is unchanged; you run the skill at milestone close or whenever stale worktrees pile up. The other option has the coordinator preview the clean-up at milestone close and put the list in its message to you.

## Why

#620: when a run ends before its Close step (context, a host refusal, an unattended fan-out), its worktree, branch, handoff slot and terminal stay behind. Pickup on 2026-12-06 still lists two merged worktrees whose runs handed off `blocked` because the host refused `ateam state prune`, and a stale coordinator worktree.

## What Changes

1. New `cleanup` skill (`.agents/skills/cleanup/SKILL.md`) with Claude and Gemini adapters, written by `ateam init` and checked by `ateam doctor`. It drives `ateam state prune` (which already removes the worktree, local branch and remote branch) and reports; it adds no remover.
2. Spec: a new *Clean-up skill* Requirement; *Adopter skills and adapter aliases* counts nine skills.
3. Docs that count or list the skills (`README.md`, `docs/adoption.md`, `docs/brownfield.md`, `.agents/README.md`, `docs/daily-use.md`).

## Scope & Non-Goals

- **In-bounds:** the files above, `internal/bootstrap` (skill list, doctor markers, template) and its tests.
- **Non-goals:** any change to `ateam state prune` or its checks; deleting remote branches that have no local worktree; closing host sessions; coordinator and contract changes (unless D5's other option is chosen).

## Definition of Done

- Skill and adapters pass `ateam doctor --check` parity; `ateam init` writes them byte-equal to this repository's copy.
- It removes nothing prune keeps: the existing prune tests that keep a dirty and an ahead-of-merged (unpushed) worktree are cited, and a live `--dry-run` on this repository is quoted on the PR.
- `task verify` and `ateam doctor --check` green.
