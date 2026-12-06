# Tasks: cleanup-skill-620

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md` and `design.md`.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D2: `ateam state prune --only <name>@<head>` (repeatable) in `cmd/ateam/main.go:291` and `internal/state/prune.go:170` (`Prune`): unnamed worktrees kept as `not in the approved preview`, a head mismatch as `moved since preview`; a dry run with any `would remove` ends with the `approve:` line (full shas, `--force` when passed). Premise: each call refreshes anew (`main.go:300-303`). Accept: real-repository tests in `internal/state/prune_test.go` keep an unnamed, a moved, and a newly eligible worktree and remove a named one; `task mutate:check` dropping the `--only` filter reports `detection`.
- [ ] 2.2 D3: under `force`, for a worktree only `force` would add, `PruneVerdict` (`prune.go:82,93,95`) allows removal only with no lease file or a lease `classifyWriterLease` (`writerstatus.go:46`) reads `stale` with reason `pid exited`; any other lease keeps it as `lease <state> (<reason>); session unverified`; forced dry-run lines read `would remove (forced)`. No new liveness mechanism. Accept: table tests, each run for a detached review checkout, a branch worktree and a coordinator worktree with `--force`: kept under an expired other-host lease, an expired other-PID-namespace lease, an expired lease with no recorded host (all `stale`/`past ttl`), a live lease, an unknown lease and an unreadable lease; removed under a same-host, same-namespace `pid exited` lease and with no lease file; existing `--force` tests updated to the new scenario text; `task mutate:check` accepting any `stale` lease reports `detection`.
- [ ] 2.3 Write `.agents/skills/cleanup/SKILL.md` (canonical line cap, `## 1.` steps): sync and list; preview `ateam state prune --dry-run --force --agent <a>` per prefix (D1); record `ateam state writer --json` and `ateam state read-handoff` for each `would remove` worktree before removal, labelling `ended` only for `stale`/`pid exited`, else `unverified` (D4); one yes naming any forced lines, then run each `approve:` line verbatim (D2, D3); on host refusal print the line for `! ` and stop; never `git worktree remove` / `git branch -D` / `git push --delete`. Accept: `ateam doctor --check` green.
- [ ] 2.4 Adapters `.claude/skills/cleanup/SKILL.md`, `.gemini/commands/cleanup.toml` on the `prepare` pattern; `internal/bootstrap`: `cleanup` in `canonicalSkills` (`bootstrap.go:29`), markers `## 1.`, `ateam state prune --dry-run`, `ateam state writer --json` (`:439`), body in `canonicalSkillBodies` (`templates.go:409`) byte-equal to 2.3. Accept: `cleanup_test.go` on the `prepare_test.go:13` pattern citing *Clean-up skill*; mutation dropping `cleanup` from `canonicalSkills` reports `detection`.
- [ ] 2.5 Promote the spec delta into `openspec/specs/harness/spec.md`; "eight" → "nine" in `README.md:78`, `docs/brownfield.md:41,129`, `docs/adoption.md:31`; list `cleanup` in `.agents/README.md` and `docs/daily-use.md`; note the `--force` change in protocol § 2 step 5's prune sentence. Accept: `task spec:check`, `task test:spec` green.
- [ ] 2.6 Evidence: quote on the PR a live `ateam state prune --dry-run --force --agent claude` from this repository's root (no removal); `task verify` and `ateam doctor --check` green. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
