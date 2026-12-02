# Proposal: judge-worktree-542
Approved-by:

## Track

`quick`: it adds no Requirement and changes no spec scenario (the scenarios of *Judge approvals under the hold-my-beer opt-in* cover the `Judged-by:` line, not where the judge runs; *ATEAM_ROLE* lease behaviour is unchanged), touches no capability under `openspec/specs/`, adds no exported surface (sentences of the shipped judge contract and coordinate skill change; no command, flag, file or `ATEAM_ROLE` value is added), and touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. A proposal judge works in the developer's worktree** (recommended). The coordinator names `.worktrees/<dev-agent>-<topic>` in the judge's prompt (under the herdr app also as `--cwd`), since git refuses to check out the change's branch in a second worktree. The judge first confirms that worktree is clean at the pull request's head, else answers "cannot decide"; it commits only `proposal.md` and `tasks.md`, then pushes that commit to the pull request branch, never forced, before posting its comment. Alternative: the judge only comments and the developer commits `Judged-by:`, which has an implementer writing its own approval line.
- **D2. Every judge starts with `ATEAM_ROLE=review`** (recommended), the value reviewers already use (#315), so its hooks write no writer lease in the developer's worktree or in the checkout any other judge starts in. Under the herdr app it is `env ATEAM_ROLE=review` before the agent CLI, as the reviewer launch; under the herdr CLI, `herdr-cli.toml`'s `--env ATEAM_ROLE=review` is kept. Alternative: a new `ATEAM_ROLE=judge` value, which needs a hook change, a spec scenario and a test for the same behaviour.
- **Unchanged:** Enjoy and T3 Code cannot set a launch environment, so a judge there still takes the lease of the checkout it starts in, as a reviewer does today (`docs/adoption.md`).

## Why

#542: under hold-my-beer, `judge.md` tells a judge to commit `Judged-by:` and remove the hold "on the change's branch", but neither it nor `coordinate/SKILL.md` § Hold-my-beer Mode says where the judge runs. The branch is checked out in the developer's worktree, so a second checkout fails, and a judge running there without `ATEAM_ROLE` takes the developer's writer lease. Judges for #568 and #582 already worked in the developer's worktree unguided.

## What Changes

1. `.agents/contracts/judge.md`: on a proposal, work in the worktree the prompt names; the clean-at-head check; commit only the two files; push, never forced, before the comment.
2. `.agents/skills/coordinate/SKILL.md` § Hold-my-beer Mode: every judge launch carries `ATEAM_ROLE=review`; a proposal judge's prompt names the developer's worktree (`--cwd` under the herdr app).
3. Shipped copies in `internal/bootstrap/templates.go`; literals in `TestInitShipsJudgeContract`; one clause in `docs/adoption.md` that a judge launch sets the variable too.

## Scope & Non-Goals

- **In-bounds:** the files above.
- **Non-goals:** `ateam hook` and the `ATEAM_ROLE` Requirement; host manifests under `.agents/hosts/` (gate files); Enjoy/T3 environment support; who may approve.

## Definition of Done

- The shipped-text test asserts the new sentences; a non-destructive mutation dropping `ATEAM_ROLE=review` from the skill template shows `detection`; parity keeps repository files equal to the templates.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
