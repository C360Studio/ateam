# Proposal: cleanup-skill-620
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:b15b18f3ffb4

## Track

`design`: `ateam init` ships a ninth canonical skill to every adopting repository (exported surface), `ateam state prune` gains a flag and a stricter lease rule, and the change adds and modifies spec Requirements. It touches no gate file, boot path or durability path. Detail and options: `design.md`. Revised after the judge's ruling on PR #670.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. Whose worktrees it clears** (recommended: every agent's, in your session only). Run by you, it covers finished worktrees and review checkouts of Claude, Codex, Gemini and Antigravity runs alike. Run by an agent, it covers only that agent's own. The other option covers only the caller's own everywhere and lists the rest.
- **D2. What your yes allows** (recommended: exactly what the preview showed). The preview ends with one ready-made command naming each removable worktree and the commit it was at. Your one yes runs that command and nothing wider: a worktree the preview kept, a new one that became removable since, or one that moved is kept, and needs a new preview. When your agent host refuses the command, it is not retried; you get the same command to run yourself. The other option lets the yes run the remover again unbounded, trusting its own re-checks.
- **D3. The override for leftover sessions** (recommended: one preview, live sessions always kept). Worktrees only the override can remove (a finished coordinator worktree, one whose session handed off within half an hour, or one whose session's process has just exited) appear in the same preview, marked as needing the override. The override lifts nothing else: every worktree, a coordinator's included, still passes D6's session check, so apart from D6's two exceptions (no session record, or the clean-up's own session) the override never removes a worktree whose session is still running or cannot be shown to have ended on this machine, for anyone who uses it, not only this skill. Only proof that the process exited here lets the clean-up call a session ended. The other option keeps today's override, which ignores running sessions, and applies the safer rule only inside this skill.
- **D6. Ordinary clean-up needs the same proof** (already decided: the owner's words "620 - yes", 2026-12-06, passed on by the coordinator, choosing its recommended option to tighten plain clean-up too). Every removal, with or without the override, needs no session record at all, the clean-up's own, or a record showing the session's process ended on this machine. Any other record (from another machine, still running, unclear, or unreadable) keeps the worktree, listed as unverified. A worktree left by an ended session elsewhere then stays until someone removes it by hand.
- **D4. Ended agent sessions** (recommended: recorded before removal, listed, never closed). Before anything is removed it records each worktree's session and lease. It calls a session ended only when it ran on this machine and its process has exited; any other is listed as unverified. It closes none.
- **D5. Who runs it** (recommended: you, when you choose). The coordinator is unchanged; you run the skill at milestone close or whenever stale worktrees pile up. The other option has the coordinator preview the clean-up at milestone close and put the list in its message to you.

## Why

#620: when a run ends before its Close step (context, a host refusal, an unattended fan-out), its worktree, branch, handoff slot and terminal stay behind. Pickup on 2026-12-06 lists two merged worktrees whose runs handed off `blocked` because the host refused `ateam state prune`, and a stale coordinator worktree. The judge's ruling found that a separate preview and removal run can remove what the preview kept, and that today's override ignores running sessions.

## What Changes

1. `ateam state prune` takes `--only <worktree>@<head>` (repeatable): it removes only the named worktrees still at the named commit, and every dry run prints the exact bounded command for what it would remove. Every removal, ordinary or forced, needs no lease file, the caller's own lease, or a lease whose process is proven exited here (D6); `--force` lifts only the coordinator rule, the 30-minute handoff window and a proven-exited lease's freshness window.
2. New `cleanup` skill with Claude and Gemini adapters, written by `ateam init` and checked by `ateam doctor`: preview, one yes, the bounded command, the session list.
3. Spec: a new *Clean-up skill* Requirement; *Prune finished worktrees the caller owns* and *Adopter skills and adapter aliases* (nine skills) modified. Docs that count or list the skills.

## Scope & Non-Goals

- **In-bounds:** `internal/state/prune.go`, `cmd/ateam/main.go` (prune flags), `internal/bootstrap`, the skill files, their tests, the specs and docs above.
- **Non-goals:** a second remover; per-item questions; deleting remote branches with no local worktree; closing host sessions; coordinator and contract changes (unless D5's other option is chosen).

## Definition of Done

- Prune tests (real git repository): a worktree absent from `--only`, one whose head moved, and one that became removable after the preview are kept; with and without `--force`, branch worktrees and detached review checkouts keep an expired other-host, other-namespace or no-host lease that plain prune removes today, and live, unknown and unreadable leases; coordinator worktrees likewise under `--force`; a missing lease, the caller's own lease, and a same-place `pid exited` lease allow removal. Existing tests keeping dirty and unpushed worktrees still pass.
- Skill and adapters pass `ateam doctor --check` parity; `ateam init` writes them byte-equal to this repository's copy.
- `task verify` and `ateam doctor --check` green.
