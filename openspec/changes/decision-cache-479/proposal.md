# Proposal: decision-cache-479
Approved-by:
Judged-by: codex (gpt-6-astra, medium) sha256:94a0fcfaeb41

## Track

`quick`: it adds no Requirement (one scenario and one clause on the existing `harness` Requirement *Dual-forge GitHub and Gitea state sync*), touches one capability, adds no exported surface (no command, flag, file or setting), and touches no gate file, boot path or durability path (`internal/state/state.go` and its tests only).

## Decisions you are making by approving

Approving accepts the recommended option of each decision unless you name another.

- **D1. A sync that read an issue's comments decides its decision line** (recommended). When you reword or delete a `Decision:` line and sync, the cached line goes, and `ateam state queue-check` stops reporting Q3. The cached line stays only when the sync could not see where it came from: an open issue whose comments it did not fully read, or a closed issue, whose comments it never lists. The other option, which the issue suggests, keeps nothing but the `resolved -> <column>` marker; it is simpler, but a sync that falls back to the comment-free list (a slow `gh` call) then drops every decision found in a comment until the next full sync.
- **D2. The `resolved -> <column>` marker is dropped when the issue is labelled `status:needs-decision` again** (recommended). Re-asking the owner no longer reads as already decided (the addendum on #479). The other option keeps the marker forever, as today.

## Why

#479, from the 2026-11-28 whole-repository review (observed on #477): `MergeForgeCards` (`internal/state/state.go:2017-2019`) copies the cached decision onto every returned card that has none, so once read a decision is never cleared until `.ateam/state.json` is rebuilt, and Q3 (`queuecheck.go:241`) keeps firing. The same copy keeps the synthetic `resolved -> <column>` marker (`state.go:2014-2016`) after the label returns.

## What Changes

1. `state.go` `MergeForgeCards`: copy a cached decision only under D1's conditions, and the marker only while the returned card is not in `needs-decision`.
2. A history test against a reference model derived from the new scenario; the property test `TestPropMergeForgeCardsHistory` updated to the new rule.

## Scope & Non-Goals

- **In-bounds:** `internal/state/state.go`, its tests, this change's spec delta.
- **Non-goals:** reading closed issues' comments; how a decision line is recognised (`findDecisionLine`); hold reasons, which keep today's copy.

## Definition of Done

- The history test above, shown able to fail by `task mutate:check` (`detection`).
- `task verify`, `ateam doctor --check`, `ateam bench --selftest` green; change archived per the Close rule.
