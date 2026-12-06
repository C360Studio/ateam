# Design: cleanup-skill-620

Drafted by claude (opus, medium) as the developer run on #620, following the read-only `design` skill; revised after two judge rulings on PR #670 (No: unbounded removal, prefix-wide `--force`, unproven "ended"; then No: `--force` must not pass a `past ttl` lease; then No: the lease check must cover ordinary candidates too). The owner then ruled D6. The owner rules.

## Context

- `cmd/ateam/main.go:291-325` (`runStatePrune`): each call refreshes (`RefreshWithBestEffortSync`, `ReconcileWorktrees`) and judges anew; flags `--agent`, `--dry-run`, `--force`. So a dry run and a later real run judge two different states: a handoff ageing past 30 minutes, a PR merging or a tree turning clean between them makes the real run remove what the preview kept (judge, correction 1).
- `internal/state/prune.go:25-105` (`PruneVerdict`): removes a clean worktree on the caller's prefix labelled `merged via #<n>` / `merged (ancestor of main)`, or a detached review checkout of a closed PR at that PR's head. `:93` keeps `<agent>/coordinator` without `force`; `:82` (review checkout) and `:95` (branch) call `occupiedBy` only when `!force`, so `--force` drops every lease check for every worktree of the prefix (correction 2).
- `prune.go:109-162` (`occupiedBy`): a lease counts when seen within `writerLeaseTTL` (10m, `state.go:730`) or `IsProcessAlive(pid)` (`:127`, no host check); a handoff from another session counts for 30 minutes; an unreadable lease or cache keeps the worktree.
- `prune.go:170-273` (`Prune`): re-reads the live head before removal (`:212-216`, `moved since refresh`), removes without `git worktree remove --force`, deletes the local branch at the approved head and the remote branch under `--force-with-lease`. The approved head is this call's refresh, not the preview's.
- `internal/state/writerstatus.go:46-68` (`classifyWriterLease`): `live` only for a same-host, same-namespace live PID within TTL; `stale` with reason `pid exited` (same host, PID gone) or `past ttl` (other host, other PID namespace or no recorded host, `:51-55` via `leaseElsewhere` `:72-83`; nothing proven); `unknown` for an incomplete lease, other host within TTL, no PID, or PID alive past TTL. `ateam state writer --json` (`main.go:276-287`) prints it for the checkout it runs in, including `hc_terminal_id` / `herdr_pane_id`.
- Spec `openspec/specs/harness/spec.md:914` (*Prune finished worktrees the caller owns*); tests `internal/state/prune_test.go:16,133,277,398,533` cover keep reasons, removal against a real repository, work added after refresh and occupancy.
- `internal/bootstrap/bootstrap.go:29` (`canonicalSkills`, eight), `:439-448` (markers), `:606` (init writes skills and adapters); `templates.go:409` (`canonicalSkillBodies`); `prepare_test.go:13` (pattern). "eight": spec `:727,731`, `README.md:78`, `docs/brownfield.md:41,129`, `docs/adoption.md:31`. `.agents/hosts/*.toml` are gate files with no close command.

## Goals / Non-Goals

**Goals:** removal bounded to what the owner approved; an override that never removes a running session's worktree; a session list that says only what the records prove.
**Non-Goals:** a second remover; per-item prompts; remote branches with no local worktree; closing host sessions; coordinator changes.

## Decisions

Given by #620 and kept by the judge: the skill reuses prune, ships with adapters via `ateam init`, D1 A, D5 A.

### D1. Whose worktrees

- **A (recommended): every prefix present, in the owner's session** (`--agent <a>` per prefix in `git worktree list`, detached review checkouts by their `<agent>-review-pr-<n>` directory). An agent run uses only its own prefix. **B:** caller's prefix only; leaves other agents' leftovers, which is #620's failure.
- *Adopter seam:* one-agent adopters see one prefix.

### D2. Bounding removal to the approved preview

- **A (recommended): `--only <name>@<head>` in prune, repeatable.** With it, `Prune` considers only listed worktrees (name as prune prints it: branch, or directory for a detached checkout) and keeps every other as `not in the approved preview`; a listed worktree whose cached head is not `<head>` is kept as `moved since preview`; a listed one still goes through `PruneVerdict` and the live-head check, so removal is the intersection of the preview and the current verdict. A dry run ends with `approve: ateam state prune --agent <a> [--force] --only <name>@<full sha> ...` naming exactly its `would remove` lines. The skill shows the preview, and on one yes runs that line verbatim; the host-refusal fallback prints the same line for `!`. Cost: one flag, ~30 lines in `prune.go`/`main.go`, tests.
- **B: owner accepts an unbound approval** (the yes authorises prune's own re-check). No code, but the judge's case stands: a worktree the owner saw kept can go.
- *Adopter seam:* plain `ateam state prune` without `--only` behaves as today save D3 and D6; only the dry-run gains its trailing `approve:` line.

### D3. `--force` and one preview

- **A (recommended): one combined preview; `--force` lifts only three keep rules, everywhere.** Every candidate, including a coordinator, uses D6: no lease file or the caller's own lease imposes no lease-based keep; any other lease permits removal only when classified stale with reason pid exited. Force lifts only the coordinator rule, the handoff window and the TTL occupancy of a proven-exited lease. All other checks remain. Only stale/pid exited evidence labels a session ended. This applies to detached review, ordinary branch and coordinator worktrees, with or without `--force`. A permitted candidate is marked `would remove (forced)` only when it needed one of those overrides. The skill previews once with `--dry-run --force` and asks its yes naming the forced lines. Cost: changes `--force` for every caller; the spec scenario "removed as if neither rule applied" is rewritten.
- **B: new rule only with `--only`.** Old `--force` stays prefix-wide for direct users, which is the hazard the judge named.
- *Adopter seam:* an adopter who relied on `--force` over another session's lease now gets `kept <name>: lease <state> (<reason>); session unverified`; protocol already says never clear another session's lease.

### D6. Lease check for every removal (owner's decision)

Ruled by the owner ("620 - yes", 2026-12-06, via the coordinator), choosing the coordinator's recommended option; the third judge traced the gap it closes: `occupiedBy` (`:109-162`) checks only a recent `LastSeen` or a local `IsProcessAlive` (`:127`), so plain prune removes a worktree whose expired lease came from another host, PID namespace or no recorded host.

- **Chosen: classifier gate on every candidate.** A lease file from a session other than the caller's permits removal only when `classifyWriterLease` returns `stale` with reason `pid exited`. `stale`/`past ttl`, `live`, `unknown` and an unreadable lease keep the worktree as `lease <state> (<reason>); session unverified`; an unreadable handoff cache keeps it too. No lease file keeps today's behaviour, and the caller's own lease does not count. Without `--force`, a proven-exited lease still within the TTL and a handoff under 30 minutes keep it as today. Reuses the existing state/reason pair; no new liveness mechanism.
- *Not chosen:* gate only `--force` candidates, leaving the plain-prune path the judge traced.
- *Adopter seam:* a worktree whose session ended on another machine is never auto-removed; its lease must expire into `pid exited` on its own host, or a person removes it.

### D4. Session evidence

- **A (recommended): capture first, label from evidence, close none.** Before running the approved line, the skill runs `ateam state writer --json` in each `would remove` worktree and reads its newest handoff (`ateam state read-handoff <agent>@<branch>`), keeping session id, lease `state`/`reason`, terminal or pane, handoff age. It labels a session `ended` only for `stale` with reason `pid exited`; every other case is `unverified`. Records are read before removal because removal deletes them.
- **B: prune prints the lease per line.** Puts evidence in the remover's output, but more prune code for a listing.
- *Adopter seam:* none; read-only.

### D5. Who runs it

- **A (recommended): the owner, via `/cleanup`.** **B:** coordinator previews at milestone close (edits coordinate skill, its shipped copy and the coordinator contract).

## Risks / Trade-offs

- Safety rests on prune, not the model's reading; the skill forbids `git worktree remove`, `git branch -D` and `git push --delete`.
- D6 strands worktrees whose session ran on another machine; they are listed unverified for a person to judge.
- Pickup's prune-candidate hint calls the same verdict, so the classifier's host and namespace lookup runs per finished worktree at session start; task 2.2 checks the hook budget.
- `--only` matching by cached head trusts the refresh; the existing live-head re-check still guards removal.

## Migration Plan

None beyond the D3 and D6 prune changes, named in the release notes. Adopters get the skill on their next `ateam init`.

## Open Questions

None that change specs or tasks beyond D1-D5 (recommended: A for each; D6 already ruled). Choosing D2 B drops tasks 2.1-2.2; D5 B adds coordinator tasks.
