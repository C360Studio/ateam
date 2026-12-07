# Tasks: coordinator-resume-706

## 1. Approval

- [ ] 1.1 Owner approves the proposal.
  Hold: OPEN-Q proposal awaits owner approval

## 2. Implementation

- [ ] 2.1 D1: the opening paragraph's sentence on `.worktrees/<agent>-coordinator` (premise: `.agents/skills/coordinate/SKILL.md:10` covers only creating it) adds: when it exists, move there, fetch, and fast-forward it to `origin/main` (`git merge --ff-only`); when that fails, stop the run and tell the owner, deleting nothing. Accept: the paragraph names both cases; `ateam doctor --check` passes.
- [ ] 2.2 D2 and wake-ups: one new paragraph after it (premise: the skill never cites pickup, and step 2's stalled-run check at `SKILL.md:18` covers only runs "whose `parent` is you"): run pickup steps 1 and 2 (`.agents/skills/pickup/SKILL.md`) in the coordinator worktree, treating your last handoff as an address to reconcile; when another coordinator is still live, stop at once without a handoff and name its terminal to the owner; otherwise message each in-flight run that handoff names (developer, reviewer, judge) with your own wake-up for its next one. Step 2's stalled-run check gains "or that the handoff you resumed from names". Accept: the text links pickup and restates none of its steps; `ateam doctor --check` passes.
- [ ] 2.3 `task verify` green on a clean tree; evidence recorded here.

## 3. Close

- [ ] 3.1 After the approving review record: archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
