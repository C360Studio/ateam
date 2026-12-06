# Design: cleanup-skill-620

Drafted by claude (opus, medium) as the developer run on #620, following the read-only `design` skill; revised after the judge's ruling on PR #670 (No: unbounded removal, prefix-wide `--force`, unproven "ended"). The owner rules.

## Context

- `cmd/ateam/main.go:291-325` (`runStatePrune`): each call refreshes (`RefreshWithBestEffortSync`, `ReconcileWorktrees`) and judges anew; flags `--agent`, `--dry-run`, `--force`. So a dry run and a later real run judge two different states: a handoff ageing past 30 minutes, a PR merging or a tree turning clean between them makes the real run remove what the preview kept (judge, correction 1).
- `internal/state/prune.go:25-105` (`PruneVerdict`): removes a clean worktree on the caller's prefix labelled `merged via #<n>` / `merged (ancestor of main)`, or a detached review checkout of a closed PR at that PR's head. `:93` keeps `<agent>/coordinator` without `force`; `:82` (review checkout) and `:95` (branch) call `occupiedBy` only when `!force`, so `--force` drops every lease check for every worktree of the prefix (correction 2).
- `prune.go:109-162` (`occupiedBy`): a lease counts when seen within `writerLeaseTTL` (10m, `state.go:730`) or `IsProcessAlive(pid)` (`:127`, no host check); a handoff from another session counts for 30 minutes; an unreadable lease or cache keeps the worktree.
- `prune.go:170-273` (`Prune`): re-reads the live head before removal (`:212-216`, `moved since refresh`), removes without `git worktree remove --force`, deletes the local branch at the approved head and the remote branch under `--force-with-lease`. The approved head is this call's refresh, not the preview's.
- `internal/state/writerstatus.go:46-68` (`classifyWriterLease`): `live` only for a same-host, same-namespace live PID within TTL; `stale` with reason `pid exited` (same host, PID gone) or `past ttl` (other host, nothing proven); `unknown` for an incomplete lease, other host within TTL, no PID, or PID alive past TTL. `ateam state writer --json` (`main.go:276-287`) prints it for the checkout it runs in, including `hc_terminal_id` / `herdr_pane_id`.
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
- *Adopter seam:* plain `ateam state prune` without `--only` behaves as today (save D3); only the dry-run gains its trailing `approve:` line.

### D3. `--force` and one preview

- **A (recommended): `--force` keeps live and unknown leases, everywhere.** In `PruneVerdict`, under `force`, keep the worktree when its lease reads `live` or `unknown` (via `classifyWriterLease`) or is unreadable, for review checkouts and branch worktrees alike; `force` then overrides only the coordinator rule, the 30-minute handoff window and a lease whose PID exited within the TTL. Forced `would remove` lines read `would remove (forced) <name>: <why it needed force>`. The skill previews once with `--dry-run --force`, so normal and override candidates sit in one list, and the yes is asked naming the forced lines. Covers ended coordinator sessions (`stale`: PID exited, or other host past TTL). Cost: changes `--force` for every caller; the spec scenario "removed as if neither rule applied" is rewritten.
- **B: new rule only with `--only`.** Old `--force` stays prefix-wide for direct users, which is the hazard the judge named.
- *Adopter seam:* an adopter who relied on `--force` over a live lease now gets `kept <name>: session <id> lease live`; protocol already says never clear another session's lease.

### D4. Session evidence

- **A (recommended): capture first, label from evidence, close none.** Before running the approved line, the skill runs `ateam state writer --json` in each `would remove` worktree and reads its newest handoff (`ateam state read-handoff <agent>@<branch>`), keeping session id, lease `state`/`reason`, terminal or pane, handoff age. It labels a session `ended` only for `stale` with reason `pid exited`; every other case is `unverified`. Records are read before removal because removal deletes them.
- **B: prune prints the lease per line.** Puts evidence in the remover's output, but more prune code for a listing.
- *Adopter seam:* none; read-only.

### D5. Who runs it

- **A (recommended): the owner, via `/cleanup`.** **B:** coordinator previews at milestone close (edits coordinate skill, its shipped copy and the coordinator contract).

## Risks / Trade-offs

- Safety rests on prune, not the model's reading; the skill forbids `git worktree remove`, `git branch -D` and `git push --delete`.
- `occupiedBy`'s `IsProcessAlive` ignores the lease host (`:127`), so an unrelated local PID can keep a worktree; that errs toward keeping and is left as is.
- `--only` matching by cached head trusts the refresh; the existing live-head re-check still guards removal.

## Migration Plan

None beyond D3's `--force` change, named in the release notes. Adopters get the skill on their next `ateam init`.

## Open Questions

None that change specs or tasks beyond D1-D5 (recommended: A for all). Choosing D2 B drops tasks 2.1-2.2; D5 B adds coordinator tasks.
