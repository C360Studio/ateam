# Tasks: coordinator-resume-706

## 1. Approval

- [x] 1.1 Owner approves the proposal: judged under hold-my-beer by codex (gpt-6-astra, medium) at sha256:eb47aa33c7a8, D1 (a) and D2 (a) (PR #714 ruling comment 7493512821).

## 2. Implementation

- [x] 2.1 D1 (a): the opening paragraph's sentence on `.worktrees/<agent>-coordinator` (premise: `.agents/skills/coordinate/SKILL.md:10` covers only creating it) adds: when it exists, move there and run pickup steps 1 and 2 before changing it; once write ownership is established, fetch and fast-forward to `origin/main` with `git merge --ff-only`; if that fails, stop and report the state, deleting nothing; read the updated contracts and host instructions before routing work. Accept: ownership precedes the fast-forward in the text; `ateam doctor --check` passes.
- [x] 2.2 D2 (a) and wake-ups: one new paragraph after it (premise: the skill never cites pickup, and step 2's stalled-run check at `SKILL.md:18` covers only runs "whose `parent` is you"), per the judge's wording (PR #714 ruling comment 7493462876): use pickup's ownership check, by host terminal and process identity, since a different session id or live lease alone is insufficient; a verified continuation in the same terminal and agent process after `/clear`, with the previous conversation no longer executing, is a resume that reconciles its last handoff and inherits its in-flight runs; a distinct live coordinator, or unestablished ownership, stops the run before mutating the worktree or routing, naming the terminal and evidence, with no handoff over its slot; a verified resume whose handoff is refused reports the refusal as a blocker and never forces. Then message each in-flight run that handoff names (developer, reviewer, judge) with your own wake-up. Step 2's stalled-run check gains "or that the handoff you resumed from names". Accept: the text links pickup, restates none of its steps and contains no `--force`; `ateam doctor --check` passes.
- [x] 2.3 `task verify` green on a clean tree; evidence recorded here.
  Evidence at `e7e711c`: `task verify` exit 0 on a clean tree; `ateam doctor --check` exit 0 (warnings only: installed binary and MCP process behind HEAD, one shared forge token). Re-run after merging `main` (merge `893d9c2`, conflict in the step 2 paragraph resolved by taking `main`'s text and reapplying the stalled-run clause): `task verify` exit 0, `ateam doctor --check` exit 0. The skill text contains no `--force`. Generated checks and mutation: not applicable, prose only.

## 3. Close

- [x] 3.1 After the approving review record: archive this change in a document-only commit, and arm auto-merge when the coordinator says so.
