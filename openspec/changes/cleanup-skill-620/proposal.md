# Proposal: cleanup-skill-620
Approved-by:

## Track

`design`: `ateam init` ships a ninth canonical skill to every adopting repository (exported surface), `ateam state prune` gains a flag, and the change adds and modifies spec Requirements. It touches no gate file, boot path or durability path. Detail and options: `design.md`. Revised after the judge's ruling on PR #670.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Whose worktrees it clears** (recommended: every agent's, in your session only). Run by you, it covers finished worktrees and review checkouts of Claude, Codex, Gemini and Antigravity runs alike. Run by an agent, it covers only that agent's own. The other option covers only the caller's own everywhere and lists the rest.
- **D2. What your yes allows** (recommended: exactly what the preview showed). The preview ends with one ready-made command naming each removable worktree and the commit it was at. Your one yes runs that command and nothing wider: a worktree the preview kept, a new one that became removable since, or one that moved is kept, and needs a new preview. When your agent host refuses the command, it is not retried; you get the same command to run yourself. The other option lets the yes run the remover again unbounded, trusting its own re-checks.
- **D3. The override for leftover sessions** (recommended: one preview, live sessions always kept). Worktrees only the override can remove (a finished coordinator worktree, one whose session handed off within half an hour, or one whose session's process has exited) appear in the same preview, marked as needing the override. The override never removes a worktree whose session is still running or cannot be shown to have ended on this machine (a session recorded on another machine counts as unproven), for anyone who uses it, not only this skill. The other option keeps today's override, which ignores running sessions, and applies the safer rule only inside this skill.
- **D4. Ended agent sessions** (recommended: recorded before removal, listed, never closed). Before anything is removed it records each worktree's session and lease. It calls a session ended only when it ran on this machine and its process has exited; any other is listed as unverified. It closes none.
- **D5. Who runs it** (recommended: you, when you choose). The coordinator is unchanged; you run the skill at milestone close or whenever stale worktrees pile up. The other option has the coordinator preview the clean-up at milestone close and put the list in its message to you.

## Why

#620: when a run ends before its Close step (context, a host refusal, an unattended fan-out), its worktree, branch, handoff slot and terminal stay behind. Pickup on 2026-12-06 lists two merged worktrees whose runs handed off `blocked` because the host refused `ateam state prune`, and a stale coordinator worktree. The judge's ruling found that a separate preview and removal run can remove what the preview kept, and that today's override ignores running sessions.

## What Changes

1. `ateam state prune` takes `--only <worktree>@<head>` (repeatable): it removes only the named worktrees still at the named commit, and every dry run prints the exact bounded command for what it would remove. `--force` keeps a worktree whose lease is live or unknown.
2. New `cleanup` skill with Claude and Gemini adapters, written by `ateam init` and checked by `ateam doctor`: preview, one yes, the bounded command, the session list.
3. Spec: a new *Clean-up skill* Requirement; *Prune finished worktrees the caller owns* and *Adopter skills and adapter aliases* (nine skills) modified. Docs that count or list the skills.

## Scope & Non-Goals

- **In-bounds:** `internal/state/prune.go`, `cmd/ateam/main.go` (prune flags), `internal/bootstrap`, the skill files, their tests, the specs and docs above.
- **Non-goals:** a second remover; per-item questions; deleting remote branches with no local worktree; closing host sessions; coordinator and contract changes (unless D5's other option is chosen).

## Definition of Done

- Prune tests (real git repository): a worktree absent from `--only`, one whose head moved, and one that became removable after the preview are kept; `--force` keeps a live-leased and an unknown-leased worktree, detached review checkouts and coordinator worktrees alike, and removes one whose process exited. Existing tests keeping dirty and unpushed worktrees still pass.
- Skill and adapters pass `ateam doctor --check` parity; `ateam init` writes them byte-equal to this repository's copy.
- `task verify` and `ateam doctor --check` green.
