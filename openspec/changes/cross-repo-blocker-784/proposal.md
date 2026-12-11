# Proposal: cross-repo-blocker-784
Approved-by:

## Track

`quick`: one existing Requirement in the `harness` capability gains a sentence and a scenario; no Requirement is added, no other capability changes, nothing exported outside `internal/state` changes, and no gate file is touched.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **Two qualified forms count as a blocker** (recommended (a)). `Depends on: <owner>/<repo>#n` and the issue's full URL (`https://<host>/<owner>/<repo>/issues/<n>`), alone or mixed with `#n` in one comma list, stop the "names no readable blocker" finding on a `status:blocked` issue. (b) Also accept free text such as `Depends on: semengine 956`; ateam could not tell a blocker from a sentence.
- **A qualified name for this same repository is read as `#n`** (recommended (a)). `Depends on: C360Studio/ateam#5` written in ateam is treated exactly like `Depends on: #5`: `next` waits on it and queue-check reports it once it closes, as `Closes` already reads such names (#623). (b) Treat every qualified name as another repository, so a copy-pasted own-repository line is never checked.
- **ateam never reads the other repository** (recommended (a), the owner's 2026-12-11 narrowing). An issue naming another repository's issue is not reported as blocked on a closed dependency, even when its local `Depends on:` issues have all closed, because that issue's state is unknown; you remove `status:blocked` by hand when the upstream fix ships. Checking the upstream state stays with #785 (Under consideration). (b) Report it once its local issues close, ignoring the other repository.
- **`next` is unchanged for other repositories** (recommended (a)). A `status:blocked` issue is already skipped; an issue without the label that names only another repository's issue is still handed out, since ateam cannot see when that issue closes. (b) Hold back any issue naming another repository's open-or-unknown issue, so it can never be handed out until the line is removed.

## Why

#784 (v0.6.3 State and queue correctness): SemMachina's five issues blocked on SemEngine fixes (#52–#56 on C360Studio/semengine #956–#960) each carry a standing Q2 finding, so their milestone can never check clean under `prepare`.

## What Changes

1. `internal/state/next.go`: the `Depends on:` line reads `#n`, `<owner>/<repo>#n` and issue URLs; a name or URL of the issue's own repository yields `#n`, any other is kept as a reference to another repository.
2. `internal/state/forge.go`, `internal/state/state.go`: the card keeps those references (`depends_on_elsewhere`) beside `depends_on`.
3. `internal/state/queuecheck.go`: Q2 passes with either; Q1 skips an issue with any reference elsewhere; the Q2 message names both forms.
4. `openspec/specs/harness/spec.md` *Queue health checks*; `docs/daily-use.md` and `.agents/skills/prepare/SKILL.md` name the qualified form.
5. Tests in `internal/state` with literal expectations.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** reading another repository's issue state or flagging a stale label (#785); free-text dependencies (decision (b)); changing `next` for other repositories (decision (b)); the board UI.

## Definition of Done

- The #784 reproduction (`status:blocked`, `Depends on: C360Studio/semengine#956`) gives no Q2 finding, and the URL form likewise; `Depends on: <own repo>#5` with #5 closed gives Q1; `#5, other/repo#9` with #5 closed gives no finding.
- Mutation checks: dropping the qualified match, and dropping the Q1 skip, are each a `detection`.
- `task verify` and `ateam doctor --check` green.
