# Proposal: judge-worktree-542
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:0d7cd6bbad7d

## Track

`quick`: it adds no Requirement; it changes one scenario of one Requirement (*Optional coordinator role*) in one capability (`harness`); it adds no exported surface (sentences of the shipped judge and developer contracts and coordinate skill change; no command, flag, file or `ATEAM_ROLE` value is added); and it touches no gate file, boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. A proposal judge edits in the developer's worktree and the developer commits** (recommended; your #585 interim of 2026-12-02). The coordinator names `.worktrees/<dev-agent>-<topic>` in the judge's prompt, since git refuses the branch in a second worktree. While the developer run is stopped at the approval hold, the judge confirms that worktree is clean at the pull request's head (else "cannot decide"), writes `Judged-by:` with the digest and removes the hold there, confirms with `task spec:queue`, and posts its ruling; it does not commit. On the coordinator's message the claiming developer run commits exactly those edits in one commit whose message names the judge run as their author and links its ruling, once `task spec:check` passes (else it hands off `blocked`), and pushes without force; it never writes or changes them. Alternative: the judge commits and pushes itself, which codex's `workspace-write` sandbox refuses today (#585: `index.lock: Operation not permitted`).
- **D2. Every judge starts with `ATEAM_ROLE=review`** (recommended), the value reviewers already use (#315), so its hooks write no writer lease in the developer's worktree or in the checkout any other judge starts in. Under the herdr app it is `env ATEAM_ROLE=review` before the agent CLI, with `--cwd` the developer's worktree for a proposal judge; under the herdr CLI, `herdr-cli.toml`'s `--env ATEAM_ROLE=review` is kept. The harness scenario that says a developer or judge herdr launch runs without it is corrected to say a developer run does and a judge run does not. Alternative: a new `ATEAM_ROLE=judge` value, which needs a hook change, a spec scenario and a test for the same behaviour.
- **Unchanged:** Enjoy and T3 Code cannot set a launch environment, so a judge there still takes the lease of the checkout it starts in, as a reviewer does today (`docs/adoption.md`).

## Why

#542: `judge.md` tells a proposal judge to commit "on the change's branch" but names no checkout. The branch is checked out in the developer's worktree, so a second checkout fails, and a judge there without `ATEAM_ROLE` takes the developer's writer lease. #585 found the judge cannot commit there either, and the owner moved the commit to the developer.

## What Changes

1. `.agents/contracts/judge.md`: a proposal judge works in the worktree its prompt names, checks it is clean at the head, edits, confirms the queue, posts, and does not commit.
2. `.agents/contracts/developer.md`: on the coordinator's message, commit the judge's edits as left, naming the judge as author, and push without force.
3. `.agents/skills/coordinate/SKILL.md` § Hold-my-beer Mode: every judge starts with `ATEAM_ROLE=review`; a proposal judge's prompt names the developer's worktree (`--cwd` under the herdr app); on an approving ruling, tell the developer run to commit the edits.
4. `openspec/specs/harness/spec.md`: the herdr-app launch scenario of *Optional coordinator role*, via this change's delta.
5. Shipped copies in `internal/bootstrap/templates.go`; literals in `internal/bootstrap/coordinator_test.go`; one clause in `docs/adoption.md` that a judge launch sets the variable too.

## Scope & Non-Goals

- **In-bounds:** the files above.
- **Non-goals:** the permanent sandbox or launch-flag fix that lets a judge commit, and posting with `gh pr comment` (#585); `ateam hook` and the `ATEAM_ROLE` Requirement; host manifests under `.agents/hosts/` (gate files); Enjoy/T3 environment support; who may approve.

## Definition of Done

- Shipped-text tests assert the new sentences and the corrected scenario's launch text; a non-destructive mutation dropping `ATEAM_ROLE=review` from the skill template's judge launch shows `detection`; parity keeps repository files equal to the templates.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
