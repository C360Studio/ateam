# Design: cleanup-skill-620

Drafted by claude (opus, medium) as the developer run on #620, following the read-only `design` skill. The owner rules.

## Context

- `internal/state/prune.go:25-105` (`PruneVerdict`): removes only a clean worktree on the caller's agent prefix labelled `merged via #<n>` or `merged (ancestor of main)`, or a detached review checkout of a closed PR; keeps dirty, `ahead of merged`, `open PR`, `no PR`, foreign-prefix, current and main checkouts. `:93` keeps `<agent>/coordinator` without `--force`; `:82`, `:95` and `occupiedBy` (`:109`) keep a worktree another session leases or handed off in the last 30 minutes.
- `prune.go:170-273` (`Prune`): deletes the local branch only at the approved head and the remote branch under `--force-with-lease`, so the issue's step 2 (delete the remote branch) is already prune's job. `--dry-run` prints `would remove`, never changes refs.
- `cmd/ateam/main.go:291-320`: `--agent` selects whose worktrees prune judges (default: the resolved caller); `--force` overrides only the occupancy and coordinator checks, for every worktree in that call.
- Spec `openspec/specs/harness/spec.md:914` (*Prune finished worktrees the caller owns*): dirty, unknown-dirty, `ahead of merged` and `no PR` are kept; tests `internal/state/prune_test.go:16` (`TestPruneVerdict`, rows `dirty` and `ahead of merged`) and `:133` (`TestPruneRemovesOnlyOwnedFinishedWorktrees`) already pin that against a real git repository.
- Spec `:1122` (*Machine-readable writer state*): `ateam state writer --json`, run in a worktree, prints `state` (`none`/`live`/`stale`/`unknown`) and the stored lease, including the herdr `hc_terminal_id` / `herdr_pane_id` (`internal/state/writerstatus_test.go:110,142`).
- `internal/bootstrap/bootstrap.go:29` (`canonicalSkills`, eight), `:439-448` (`requiredSkillMarkers`), `:606` (init writes each canonical skill and both adapters); `internal/bootstrap/templates.go:409` (`canonicalSkillBodies`); `internal/bootstrap/prepare_test.go:13` is the pattern for an init/doctor test. "eight" appears in spec `:727,731`, `README.md:78`, `docs/brownfield.md:41,129`, `docs/adoption.md:31`.
- `.agents/hosts/*.toml` are gate files (`scripts/gate-files.sh`); none carries a close-session command.
- Live evidence (pickup, 2026-12-06): `claude/agent-text-contradictions` (#658) and `claude/fix-or-disclose` (#659) are merged, clean, and handed off `blocked` because the host's auto-mode classifier refused `ateam state prune`; the owner reports the same refusal on #613 and #657 while four other runs' prunes succeeded.

## Goals / Non-Goals

**Goals:** one owner-run skill that turns pickup's stale list into removals prune already allows, one yes, and a list of what stays and why.
**Non-Goals:** a second remover or new prune flag; per-item selection (prune has none); remote branches with no local worktree (the forge's delete-head-branch setting); closing host sessions; coordinator changes.

## Decisions

Given by #620: the skill reuses prune, ships with adapters via `ateam init`, and never touches dirty, unpushed, unmerged or live-leased work.

### D1. Whose worktrees

- **A (recommended): every agent prefix present, in the owner's session.** Run `ateam state prune --dry-run --agent <a>` for each prefix `git worktree list` shows (`claude`, `codex`, `gemini`, `agy`). An agent run (no owner present) uses only its own prefix, as protocol § 2 step 5 already lets it. Cost: none in code; the owner's yes covers other agents' finished work, which protocol "never remove a worktree you do not own" permits because the owner owns all.
- **B: caller's prefix only, everywhere.** Others listed. Leaves codex/gemini leftovers until that agent runs again, which is the failure #620 describes.
- *Adopter seam:* an adopter with one agent sees one prefix; nothing changes for them.

### D2. Approval and host refusal

- **A (recommended): one yes on the full dry-run, then the same commands without `--dry-run`.** The preview prints every `would remove` and `kept <name>: <reason>` line verbatim. Prune re-checks at removal, so a worktree that moved is kept. When the host refuses the command, do not retry or rephrase it: print each exact command for the owner to run as `! ateam state prune --agent <a>` and stop. Cost: the owner types one line per refused prefix.
- **B: ask per item (the issue's draft).** Prune cannot remove one named worktree, so per-item asks would need a new flag (ladder step 1: not needed) and turn ten removals into ten prompts.
- *Adopter seam:* a host with no permission classifier never sees the fallback.

### D3. `--force`

- **A (recommended): never in the batch; offered per prefix by name.** For each prefix with a `coordinator worktree` or occupancy keep line, run `--dry-run --force --agent <a>` and show only the lines it adds; run `--force` only when the owner's yes names it. Cost: a second question when such lines exist.
- **B: include `--force` in the one yes.** Shorter, but `--force` lifts occupancy for every worktree of that prefix, including a session that is still working.
- *Adopter seam:* none.

### D4. Host sessions

- **A (recommended): list only.** For each removed or kept worktree, read `ateam state writer --json` and the newest handoff; name ended (`stale`/`none`) sessions by herdr terminal or pane, or Enjoy/T3 conversation when a handoff names one. Closing stays the owner's.
- **B: close via a host-manifest command.** Needs a new key in each `.agents/hosts/*.toml` (gate files, owner approval each) and closes another run's session, which is destructive and host-specific.
- *Adopter seam:* none until a host ships a close command; a follow-up can add it.

### D5. Who runs it

- **A (recommended): the owner, via `/cleanup`.** No coordinator, contract or shipped-coordinate change.
- **B: the coordinator previews at milestone close** and puts the D2 preview in its owner message. Edits the coordinate skill, its shipped copy and the coordinator contract; cleanup would still wait for the owner's yes.
- *Adopter seam:* under A, nothing runs unprompted.

## Risks / Trade-offs

- The skill is prose run by a model; its safety rests on prune's checks, not the model's reading. The skill text forbids `git worktree remove`, `git branch -D` and `git push --delete` so a refusal is not "worked around".
- A host classifier may refuse prune in the owner's session too; D2's fallback is the only path then.
- Branches deleted by prune but still cited by an open handoff slot leave that slot; pickup already labels it stale.

## Migration Plan

None: a new file set. Existing adopters get it on their next `ateam init` (missing files only).

## Open Questions

None that change specs or tasks beyond D1-D5 (recommended: A for all). Choosing D5 B adds tasks for the coordinate skill and coordinator contract.
