# Proposal: judge-commit-585
Approved-by:
Judged-by: codex (gpt-6-astra, high) sha256:f1711313e068

## Track

`quick`: it adds no Requirement and changes no spec scenario (*Judge approvals under the hold-my-beer opt-in* says what a `Judged-by:` line counts as, not who commits it), touches no capability under `openspec/specs/`, adds no exported surface (sentences of the shipped judge and developer contracts and the coordinate skill change; no command, flag, file or setting is added), and touches no gate file (`.agents/hosts/herdr.toml` stays as it is), boot path or durability path.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. The developer run commits a proposal judge's record** (recommended; your interim of 2026-12-02 made permanent). Every proposal judge, whatever its agent, writes `Judged-by:` in `proposal.md` and removes the hold in `tasks.md`, leaves both edits uncommitted, and quotes its `Judged-by:` line in its comment. When the coordinator tells the developer run to resume, it checks that the working tree changes only those two lines and that the line matches the comment, commits them in one commit whose message names the judge and links its comment, and pushes. A judge then makes no git writes, so a codex judge runs under the reviewer's sandbox flags unchanged. Alternative: launch a codex judge with `-s danger-full-access` so it can commit, which gives an unattended `-a never` run your full user rights, as the agy opt-in does, for one commit.
- **D2. A judge posts its ruling with `gh`** (recommended): `gh pr comment` or `gh issue comment`, on Gitea the API, never a connector tool, which under `-a never` waits for an approval nobody can give. It goes in the judge contract and in the coordinator's judge prompt.
- **D3. This replaces the commit-and-push part of #542's D1** (PR #588, still awaiting approval). A proposal judge still works in the developer's worktree and still checks that it is clean at the pull request head, but it no longer commits or pushes. Whichever of the two pull requests merges second carries the reconciled sentence.

## Why

#585: under hold-my-beer with the herdr app, a codex judge starts with the reviewer's `-s workspace-write` flags, and codex keeps `.git` read-only there even with the common dir added by `--add-dir`. All three approval judges on 2026-12-02 (#578, #579, #580) ruled and edited the files but could not commit (`index.lock: Operation not permitted`). A judge commit adds no proof: it carries the same git identity and forge login as the developer's (ADR 0001), so its comment is the record either way.

## What Changes

1. `.agents/contracts/judge.md`: leave the two edits uncommitted, quote the line in the comment, post with `gh`.
2. `.agents/contracts/developer.md`: on resuming from a judge's proposal ruling, check and commit the judge's two edits, naming the judge, and push.
3. `.agents/skills/coordinate/SKILL.md` § Hold-my-beer Mode: the judge prompt says to post with `gh`; the resume message names the commit.
4. Shipped copies in `internal/bootstrap/`; literals in `internal/bootstrap/coordinator_test.go`; `docs/model-review.md` § Hold-my-beer *Record*; the ADR 0003 judge row.

## Scope & Non-Goals

- **In-bounds:** the files above.
- **Non-goals:** `.agents/hosts/*.toml` (gate files) and the codex sandbox flags; `task verify` inside a judge's sandbox (a judge runs no gates); milestone and label rulings, which commit nothing; where a judge runs and `ATEAM_ROLE` (#542).

## Definition of Done

- The shipped-text test asserts the new judge and developer sentences; a non-destructive mutation removing the developer's commit sentence from its template shows `detection`; parity keeps repository files equal to the templates.
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
