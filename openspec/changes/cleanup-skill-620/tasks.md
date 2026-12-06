# Tasks: cleanup-skill-620

## 1. Approval

- [ ] 1.1 Owner approves `proposal.md` and `design.md`.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 Write `.agents/skills/cleanup/SKILL.md` (≤ the canonical line cap, `## 1.` numbered steps): sync and list (`ateam state sync`, `ateam state pickup`, `git worktree list`), preview (`ateam state prune --dry-run --agent <a>` per prefix, D1), one yes then run (D2), `--force` only on a named yes (D3), host refusal prints the `! ateam state prune --agent <a>` line and stops, session list from `ateam state writer --json` and handoffs (D4), never `git worktree remove` / `git branch -D` / `git push --delete`. Premise: `internal/state/prune.go:25,170`, `cmd/ateam/main.go:291`. Accept: `ateam doctor --check` green.
- [ ] 2.2 Add `.claude/skills/cleanup/SKILL.md` and `.gemini/commands/cleanup.toml` on the `prepare` adapter pattern. Premise: `.claude/skills/prepare/SKILL.md`. Accept: doctor parity green.
- [ ] 2.3 `internal/bootstrap`: add `cleanup` to `canonicalSkills` (`bootstrap.go:29`), markers `## 1.`, `ateam state prune --dry-run`, `ateam state writer --json` (`:439`), and the body to `canonicalSkillBodies` (`templates.go:409`) byte-equal to 2.1. Accept: a `cleanup_test.go` on the `prepare_test.go:13` pattern (init writes all three files, shipped == repository, doctor fails without each marker), citing *Clean-up skill*; `task mutate:check` dropping `cleanup` from `canonicalSkills` reports `detection`.
- [ ] 2.4 Promote the spec delta: *Clean-up skill* into `openspec/specs/harness/spec.md`; "eight" → "nine" there and in `README.md:78`, `docs/brownfield.md:41,129`, `docs/adoption.md:31`; list `cleanup` in `.agents/README.md` and `docs/daily-use.md`. Accept: `task spec:check`, `task test:spec` green.
- [ ] 2.5 Evidence: quote on the PR a live `ateam state prune --dry-run --agent claude` from this repository's root (no removal), and cite `TestPruneVerdict` rows `dirty` / `ahead of merged` and `TestPruneRemovesOnlyOwnedFinishedWorktrees` as the dirty/unpushed fixture. Accept: quoted.
- [ ] 2.6 `task verify` and `ateam doctor --check` green. Gate files: this change will touch none.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, hand off `holding`, and arm auto-merge when the coordinator says so.
