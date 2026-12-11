# Proposal: cross-repo-blocker-784
Approved-by:
Judged-by: codex (gpt-6.2-astra, medium) sha256:8bd010681d1f

## Track

`quick`: one existing Requirement in the `harness` capability gains a scenario; no Requirement is added, no other capability changes, nothing exported outside `internal/state` changes, and no gate file is touched.

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **A blocker in another repository counts, and is never checked** (recommended (a), the judge's 2026-12-11 scope on PR #790). A `status:blocked` issue whose `Depends on:` line names `<owner>/<repo>#n` or an issue's full URL, alone or in a comma list with `#n` in either order, no longer shows "names no readable blocker". While that issue's state is unknown, queue-check never says every blocker is closed, even after the local `#n` issues close: you remove `status:blocked` by hand when the upstream fix ships. A qualified name is never scheduled: `next` waits only on bare `#n`, exactly as today, even when the name is this same repository. Reading the other repository's state and flagging a stale label stay with #785 (Under consideration). (b) Report the issue as blocked on closed issues once its local `#n` issues close, ignoring the qualified blocker.

## Why

#784 (v0.6.3 State and queue correctness): SemMachina's five issues blocked on SemEngine fixes (#52–#56 on C360Studio/semengine #956–#960) each carry a standing Q2 finding, so their milestone can never check clean under `prepare`.

## What Changes

1. `internal/state/next.go`: the `Depends on:` line also accepts `<owner>/<repo>#n` and issue URLs in its comma list; bare `#n` are returned as today, and a qualified entry adds no number but reports that a qualified blocker is present.
2. `internal/state/forge.go`, `internal/state/state.go`: the card caches one boolean, `depends_on_elsewhere`, beside `depends_on`.
3. `internal/state/queuecheck.go`: Q2 passes with the boolean; Q1 is skipped while it is set; the unread-comments finding is unchanged; the Q2 message names both forms.
4. `openspec/specs/harness/spec.md` *Queue health checks*; `docs/daily-use.md` and `.agents/skills/prepare/SKILL.md` name the qualified form.
5. Tests in `internal/state` with literal expectations.

## Scope & Non-Goals

- **In-bounds:** the files above and this change.
- **Non-goals:** reading another repository's issue state or flagging a stale label (#785); scheduling on a qualified name; comparing a qualified name with this repository; the board UI.

## Definition of Done

- The #784 reproduction (`status:blocked`, `Depends on: C360Studio/semengine#956`) and its URL form give no Q2 finding; `#5, other/repo#9` and `other/repo#9, #5` with #5 closed give no Q1; `Depends on: #5` alone with #5 closed still gives Q1; an unlabelled issue with `Depends on: C360Studio/ateam#5`, #5 open, is still named by `next`.
- Mutation checks: dropping the qualified match, and dropping the Q1 skip, are each a `detection`.
- `task verify` and `ateam doctor --check` green.
